package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	pb "piryth/ias/api/proto"

	"github.com/spf13/cobra"
)

// opTimeout bounds each RPC of the apply phase, not the whole batch.
const opTimeout = 10 * time.Second

var autoApprove bool

var applyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Deploys CUE workflows to the execution engine",
	Run: func(cmd *cobra.Command, args []string) {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()

		conn, client, plan := loadPlan(ctx)
		defer conn.Close()

		PrintDetailedPlan(plan.Changes)
		if len(plan.Changes) == 0 {
			return
		}

		if !autoApprove && !confirm(os.Stdin) {
			fmt.Println("Apply cancelled.")
			return
		}

		if failed := executePlan(context.Background(), client, plan.Changes); failed > 0 {
			log.Fatalf("Error: %d change(s) failed. Run 'iascli plan' to see what is left.", failed)
		}
	},
}

func init() {
	applyCmd.Flags().BoolVar(&autoApprove, "auto-approve", false, "Skip interactive approval of the plan")
}

// confirm asks the user to type "yes", like terraform apply.
func confirm(in io.Reader) bool {
	fmt.Print("\nDo you want to perform these actions? Only 'yes' will be accepted: ")
	answer, _ := bufio.NewReader(in).ReadString('\n')
	return strings.TrimSpace(answer) == "yes"
}

// executePlan sends each change to the server and returns how many failed.
// It keeps going after a failure: the next plan shows whatever is left.
func executePlan(ctx context.Context, client pb.AutomateServiceClient, changes []DetailedChange) int {
	failed := 0
	for _, c := range changes {
		if err := applyChange(ctx, client, c); err != nil {
			failed++
			fmt.Printf("%sError: workflow.%s: %v%s\n", colorRed, c.ResourceId, err, colorReset)
			continue
		}
		fmt.Printf("workflow.%s: %s complete\n", c.ResourceId, strings.ToLower(string(c.Action)))
	}

	fmt.Printf("\nApply complete! %d succeeded, %d failed.\n", len(changes)-failed, failed)
	return failed
}

func applyChange(ctx context.Context, client pb.AutomateServiceClient, c DetailedChange) error {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()

	switch c.Action {
	case ActionCreate, ActionUpdate:
		res, err := client.ApplyWorkflow(ctx, &pb.ApplyRequest{Workflow: c.Desired})
		if err != nil {
			return err
		}
		if !res.GetSuccess() {
			return fmt.Errorf("server rejected apply: %s", res.GetMessage())
		}
	case ActionDelete:
		res, err := client.DeleteWorkflow(ctx, &pb.DeleteRequest{Id: c.ResourceId})
		if err != nil {
			return err
		}
		if !res.GetSuccess() {
			return fmt.Errorf("server rejected delete: %s", res.GetMessage())
		}
	default:
		return fmt.Errorf("unknown action %q", c.Action)
	}
	return nil
}
