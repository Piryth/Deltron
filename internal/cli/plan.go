package cli

import (
	"context"
	"log"
	pb "piryth/ias/api/proto"
	"piryth/ias/internal/cli/parser"
	"sort"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/testing/protocmp"
)

type ActionType string

const (
	ActionCreate ActionType = "CREATE"
	ActionUpdate ActionType = "UPDATE"
	ActionDelete ActionType = "DELETE"
)

type Plan struct {
	Changes []DetailedChange
}

var planCmd = &cobra.Command{
	Use:   "plan",
	Short: "Runs diff between repo and remote",
	Run: func(cmd *cobra.Command, args []string) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		conn, _, plan := loadPlan(ctx)
		defer conn.Close()

		PrintDetailedPlan(plan.Changes)
	},
}

// loadPlan evaluates the local CUE project, fetches the remote workflows and
// diffs them. The caller owns the returned connection.
func loadPlan(ctx context.Context) (*grpc.ClientConn, pb.AutomateServiceClient, *Plan) {
	log.Println("Evaluating current project configuration")

	// 1. Get workflows from local repo (CUE)
	config, workflowsProto, err := parser.ParseProject(".")
	if err != nil {
		log.Fatalf("Error: CUE compilation failed: %v", err)
	}

	if len(workflowsProto) == 0 {
		log.Fatalf("Warning: No workflows were defined in this CUE package.")
	}

	if config.Server.Address == "" {
		log.Fatalf("Error: Could not find a valid 'server.address' in your CUE configuration.")
	}
	log.Printf("Found destination server: %s\n", config.Server.Address)

	// 2. Initialize gRPC connection and fetch remote workflows
	conn, err := grpc.DialContext(
		ctx,
		config.Server.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		log.Fatalf("Error: Could not connect to gRPC server %s: %v", config.Server.Address, err)
	}

	client := pb.NewAutomateServiceClient(conn)
	res, err := client.ListWorkflows(ctx, &pb.ListRequest{})
	if err != nil {
		log.Fatalf("Error: Failed to list workflows from remote server: %v", err)
	}
	if !res.GetSuccess() {
		log.Fatalf("Error: Server failed to list workflows: %s", res.GetMessage())
	}

	// 3. Compute the detailed Terraform-style plan
	return conn, client, runPlan(res.Workflows, workflowsProto)
}

func runPlan(remoteWf []*pb.Workflow, localWf []*pb.Workflow) *Plan {
	plan := &Plan{}

	// O(n) normalization
	remoteMap := indexById(remoteWf)
	localMap := indexById(localWf)

	// Node order is not meaningful (the server builds it from a map).
	// cmpopts.SortSlices does not apply once protocmp.Transform is used:
	// protocmp.SortRepeated is its protobuf-aware equivalent.
	cmpOpts := []cmp.Option{
		protocmp.Transform(),
		protocmp.SortRepeated(func(a, b *pb.Node) bool { return a.GetId() < b.GetId() }),
		cmpopts.EquateEmpty(),
	}

	// CREATE & UPDATE
	for id, desired := range localMap {
		current, exists := remoteMap[id]
		if !exists {
			plan.Changes = append(plan.Changes, DetailedChange{
				ResourceId: id,
				Action:     ActionCreate,
				Desired:    desired,
			})
			continue
		}

		if diff := cmp.Diff(current, desired, cmpOpts...); diff != "" {
			plan.Changes = append(plan.Changes, DetailedChange{
				ResourceId: id,
				Action:     ActionUpdate,
				Current:    current,
				Desired:    desired,
				FieldDiffs: ComputeFieldDiffs(current, desired),
			})
		}
	}

	// DELETE
	for id, current := range remoteMap {
		if _, exists := localMap[id]; !exists {
			plan.Changes = append(plan.Changes, DetailedChange{
				ResourceId: id,
				Action:     ActionDelete,
				Current:    current,
			})
		}
	}

	sort.Slice(plan.Changes, func(i, j int) bool {
		return plan.Changes[i].ResourceId < plan.Changes[j].ResourceId
	})

	return plan
}

func indexById(wfs []*pb.Workflow) map[string]*pb.Workflow {
	m := make(map[string]*pb.Workflow, len(wfs))
	for _, wf := range wfs {
		m[wf.Id] = wf
	}
	return m
}
