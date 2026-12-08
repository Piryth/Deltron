package cli

import (
	"context"
	"fmt"
	"io"
	"sort"
	"text/tabwriter"
	"time"

	pb "piryth/ias/api/proto"
	"piryth/ias/internal/cli/parser"

	"github.com/spf13/cobra"
)

// listCmd only groups the list subcommands: run alone, it prints its usage.
var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "Lists resources deployed on the remote server",
}

var listWorkflowsID string

var listWorkflowsCmd = &cobra.Command{
	Use:           "workflows",
	Short:         "Lists workflows deployed on the remote server",
	Args:          cobra.NoArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE:          runListWorkflows,
}

func init() {
	listWorkflowsCmd.Flags().StringVar(&listWorkflowsID, "id", "", "only show the workflow with this ID")
	listCmd.AddCommand(listWorkflowsCmd)
}

func runListWorkflows(cmd *cobra.Command, args []string) error {
	// The server address is read from the CUE project configuration
	config, _, err := parser.ParseProject(".")
	if err != nil {
		return fmt.Errorf("CUE compilation failed: %w", err)
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), 10*time.Second)
	defer cancel()

	res, err := listRemoteWorkflows(ctx, config.Server.Address)
	if err != nil {
		return err
	}
	if !res.GetSuccess() {
		return fmt.Errorf("server failed to list workflows: %s", res.GetMessage())
	}

	wfs, err := filterWorkflows(res.GetWorkflows(), listWorkflowsID)
	if err != nil {
		return err
	}
	return renderWorkflows(cmd.OutOrStdout(), wfs)
}

// filterWorkflows keeps the workflow with the given ID, or all of them when id is empty.
func filterWorkflows(wfs []*pb.Workflow, id string) ([]*pb.Workflow, error) {
	if id == "" {
		return wfs, nil
	}
	for _, wf := range wfs {
		if wf.GetId() == id {
			return []*pb.Workflow{wf}, nil
		}
	}
	return nil, fmt.Errorf("workflow %q not found", id)
}

// renderWorkflows prints workflows as a table sorted by ID.
func renderWorkflows(out io.Writer, wfs []*pb.Workflow) error {
	if len(wfs) == 0 {
		_, err := fmt.Fprintln(out, "No workflows deployed.")
		return err
	}

	sorted := make([]*pb.Workflow, len(wfs))
	copy(sorted, wfs)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].GetId() < sorted[j].GetId() })

	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tTRIGGER\tNODES\tDESCRIPTION")
	for _, wf := range sorted {
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\n",
			wf.GetId(),
			wf.GetName(),
			wf.GetTrigger().GetType(),
			len(wf.GetGraph().GetNodes()),
			wf.GetDescription(),
		)
	}
	return w.Flush()
}
