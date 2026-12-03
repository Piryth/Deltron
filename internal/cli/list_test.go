package cli

import (
	"bytes"
	"strings"
	"testing"

	pb "piryth/ias/api/proto"
)

func testWorkflows() []*pb.Workflow {
	return []*pb.Workflow{
		{
			Id:          "wf-b",
			Name:        "backup",
			Description: "nightly backup",
			Trigger:     &pb.Trigger{Type: "cron"},
			Graph:       &pb.Graph{Entrypoint: "n1", Nodes: []*pb.Node{{Id: "n1"}, {Id: "n2"}}},
		},
		{
			Id:      "wf-a",
			Name:    "echo",
			Trigger: &pb.Trigger{Type: "manual"},
			Graph:   &pb.Graph{Entrypoint: "n1", Nodes: []*pb.Node{{Id: "n1"}}},
		},
	}
}

func TestFilterWorkflows(t *testing.T) {
	wfs := testWorkflows()

	tests := []struct {
		name    string
		id      string
		wantIDs []string
		wantErr bool
	}{
		{name: "no id returns all", id: "", wantIDs: []string{"wf-b", "wf-a"}},
		{name: "existing id", id: "wf-a", wantIDs: []string{"wf-a"}},
		{name: "unknown id", id: "nope", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := filterWorkflows(wfs, tt.id)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.wantIDs) {
				t.Fatalf("got %d workflows, want %d", len(got), len(tt.wantIDs))
			}
			for i, wf := range got {
				if wf.GetId() != tt.wantIDs[i] {
					t.Errorf("workflow %d: got id %q, want %q", i, wf.GetId(), tt.wantIDs[i])
				}
			}
		})
	}
}

func TestRenderWorkflows(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		var buf bytes.Buffer
		if err := renderWorkflows(&buf, nil); err != nil {
			t.Fatal(err)
		}
		if got := buf.String(); got != "No workflows deployed.\n" {
			t.Errorf("got %q", got)
		}
	})

	t.Run("table sorted by id", func(t *testing.T) {
		var buf bytes.Buffer
		wfs := testWorkflows()
		if err := renderWorkflows(&buf, wfs); err != nil {
			t.Fatal(err)
		}

		lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
		if len(lines) != 3 {
			t.Fatalf("got %d lines, want 3:\n%s", len(lines), buf.String())
		}
		wantRows := [][]string{
			{"ID", "NAME", "TRIGGER", "NODES", "DESCRIPTION"},
			{"wf-a", "echo", "manual", "1"},
			{"wf-b", "backup", "cron", "2", "nightly", "backup"},
		}
		for i, want := range wantRows {
			got := strings.Fields(lines[i])
			if strings.Join(got, " ") != strings.Join(want, " ") {
				t.Errorf("line %d: got %q, want %q", i, got, want)
			}
		}
		if wfs[0].GetId() != "wf-b" {
			t.Error("renderWorkflows must not reorder the caller's slice")
		}
	})

	t.Run("missing trigger and graph", func(t *testing.T) {
		var buf bytes.Buffer
		if err := renderWorkflows(&buf, []*pb.Workflow{{Id: "bare", Name: "bare"}}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(buf.String(), "bare") {
			t.Errorf("got %q", buf.String())
		}
	})
}

func TestListCommand(t *testing.T) {
	t.Run("ls alias and workflows subcommand", func(t *testing.T) {
		cmd, args, err := rootCmd.Find([]string{"ls", "workflows", "--id", "x"})
		if err != nil {
			t.Fatal(err)
		}
		if cmd != listWorkflowsCmd {
			t.Errorf("resolved %q, want list workflows", cmd.CommandPath())
		}
		if len(args) != 2 {
			t.Errorf("unexpected args %v", args)
		}
	})

	t.Run("list alone prints usage", func(t *testing.T) {
		var out bytes.Buffer
		rootCmd.SetOut(&out)
		rootCmd.SetArgs([]string{"list"})
		t.Cleanup(func() {
			rootCmd.SetOut(nil)
			rootCmd.SetArgs(nil)
		})

		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out.String(), "workflows") || !strings.Contains(out.String(), "Usage:") {
			t.Errorf("expected usage listing the workflows subcommand, got:\n%s", out.String())
		}
	})

	t.Run("id flag", func(t *testing.T) {
		if listWorkflowsCmd.Flags().Lookup("id") == nil {
			t.Error("list workflows must expose an --id flag")
		}
	})
}
