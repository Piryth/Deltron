package cli

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	pb "piryth/ias/api/proto"
)

func planWorkflow(id string) *pb.Workflow {
	return &pb.Workflow{
		Id:          id,
		Name:        id + "-name",
		Description: "desc",
		Trigger:     &pb.Trigger{Type: "cron", Config: map[string]string{"schedule": "* * * * *"}},
		Graph: &pb.Graph{
			Entrypoint: "n1",
			Nodes: []*pb.Node{
				{Id: "n1", Type: "command", OnSuccess: "n2", Config: map[string]string{"command": "echo 1"}},
				{Id: "n2", Type: "command", Config: map[string]string{"command": "echo 2"}},
			},
		},
	}
}

func actionsByID(p *Plan) map[string]ActionType {
	m := make(map[string]ActionType, len(p.Changes))
	for _, c := range p.Changes {
		m[c.ResourceId] = c.Action
	}
	return m
}

func TestRunPlan(t *testing.T) {
	t.Run("create update delete", func(t *testing.T) {
		changed := planWorkflow("keep-changed")
		changed.Name = "renamed"

		remote := []*pb.Workflow{planWorkflow("keep-same"), planWorkflow("keep-changed"), planWorkflow("gone")}
		local := []*pb.Workflow{planWorkflow("keep-same"), changed, planWorkflow("new")}

		plan := runPlan(remote, local)

		want := map[string]ActionType{
			"new":          ActionCreate,
			"keep-changed": ActionUpdate,
			"gone":         ActionDelete,
		}
		got := actionsByID(plan)
		if len(got) != len(want) {
			t.Fatalf("got changes %v, want %v", got, want)
		}
		for id, action := range want {
			if got[id] != action {
				t.Errorf("%s: got %q, want %q", id, got[id], action)
			}
		}
	})

	t.Run("sorted by resource id", func(t *testing.T) {
		plan := runPlan(nil, []*pb.Workflow{planWorkflow("c"), planWorkflow("a"), planWorkflow("b")})
		var ids []string
		for _, c := range plan.Changes {
			ids = append(ids, c.ResourceId)
		}
		if strings.Join(ids, ",") != "a,b,c" {
			t.Errorf("got order %v", ids)
		}
	})

	t.Run("node order does not matter", func(t *testing.T) {
		reordered := planWorkflow("wf")
		nodes := reordered.Graph.Nodes
		reordered.Graph.Nodes = []*pb.Node{nodes[1], nodes[0]}

		if plan := runPlan([]*pb.Workflow{planWorkflow("wf")}, []*pb.Workflow{reordered}); len(plan.Changes) != 0 {
			t.Errorf("expected no changes, got %+v", plan.Changes)
		}
	})

	t.Run("nil and empty maps are equal", func(t *testing.T) {
		remote := planWorkflow("wf")
		remote.Graph.Nodes[1].Config = nil
		local := planWorkflow("wf")
		local.Graph.Nodes[1].Config = map[string]string{}

		if plan := runPlan([]*pb.Workflow{remote}, []*pb.Workflow{local}); len(plan.Changes) != 0 {
			t.Errorf("expected no changes, got %+v", plan.Changes)
		}
	})

	t.Run("every update explains itself", func(t *testing.T) {
		// cmp.Diff flags these as updates: the field diffs must not be empty.
		mutations := map[string]func(*pb.Workflow){
			"description": func(wf *pb.Workflow) { wf.Description = "other" },
			"on_success":  func(wf *pb.Workflow) { wf.Graph.Nodes[0].OnSuccess = "" },
		}
		for name, mutate := range mutations {
			t.Run(name, func(t *testing.T) {
				local := planWorkflow("wf")
				mutate(local)
				plan := runPlan([]*pb.Workflow{planWorkflow("wf")}, []*pb.Workflow{local})
				if len(plan.Changes) != 1 || plan.Changes[0].Action != ActionUpdate {
					t.Fatalf("expected one update, got %+v", plan.Changes)
				}
				if len(plan.Changes[0].FieldDiffs) == 0 {
					t.Error("update without any field diff")
				}
			})
		}
	})
}

func TestComputeFieldDiffs(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*pb.Workflow)
		want   FieldDiff
	}{
		{
			name:   "name",
			mutate: func(wf *pb.Workflow) { wf.Name = "other" },
			want:   FieldDiff{Path: "name", OldValue: `"wf-name"`, NewValue: `"other"`},
		},
		{
			name:   "description",
			mutate: func(wf *pb.Workflow) { wf.Description = "other" },
			want:   FieldDiff{Path: "description", OldValue: `"desc"`, NewValue: `"other"`},
		},
		{
			name:   "trigger removed",
			mutate: func(wf *pb.Workflow) { wf.Trigger = nil },
			want:   FieldDiff{Path: "trigger", OldValue: "(present)", NewValue: "null"},
		},
		{
			name:   "trigger type",
			mutate: func(wf *pb.Workflow) { wf.Trigger.Type = "manual" },
			want:   FieldDiff{Path: "trigger.type", OldValue: `"cron"`, NewValue: `"manual"`},
		},
		{
			name:   "trigger config changed",
			mutate: func(wf *pb.Workflow) { wf.Trigger.Config["schedule"] = "@daily" },
			want:   FieldDiff{Path: "trigger.config.schedule", OldValue: `"* * * * *"`, NewValue: `"@daily"`},
		},
		{
			name:   "trigger config added",
			mutate: func(wf *pb.Workflow) { wf.Trigger.Config["tz"] = "UTC" },
			want:   FieldDiff{Path: "trigger.config.tz", OldValue: "(none)", NewValue: `"UTC"`},
		},
		{
			name:   "trigger config removed",
			mutate: func(wf *pb.Workflow) { delete(wf.Trigger.Config, "schedule") },
			want:   FieldDiff{Path: "trigger.config.schedule", OldValue: `"* * * * *"`, NewValue: "(removed)"},
		},
		{
			name:   "graph removed",
			mutate: func(wf *pb.Workflow) { wf.Graph = nil },
			want:   FieldDiff{Path: "graph", OldValue: "(present)", NewValue: "null"},
		},
		{
			name:   "entrypoint",
			mutate: func(wf *pb.Workflow) { wf.Graph.Entrypoint = "n2" },
			want:   FieldDiff{Path: "graph.entrypoint", OldValue: `"n1"`, NewValue: `"n2"`},
		},
		{
			name:   "node type",
			mutate: func(wf *pb.Workflow) { wf.Graph.Nodes[1].Type = "http" },
			want:   FieldDiff{Path: "graph.nodes[n2].type", OldValue: `"command"`, NewValue: `"http"`},
		},
		{
			name:   "node on_success",
			mutate: func(wf *pb.Workflow) { wf.Graph.Nodes[0].OnSuccess = "" },
			want:   FieldDiff{Path: "graph.nodes[n1].on_success", OldValue: `"n2"`, NewValue: `""`},
		},
		{
			name:   "node config",
			mutate: func(wf *pb.Workflow) { wf.Graph.Nodes[1].Config["command"] = "echo 3" },
			want:   FieldDiff{Path: "graph.nodes[n2].config.command", OldValue: `"echo 2"`, NewValue: `"echo 3"`},
		},
		{
			name:   "node removed",
			mutate: func(wf *pb.Workflow) { wf.Graph.Nodes = wf.Graph.Nodes[:1] },
			want:   FieldDiff{Path: "graph.nodes[n2]", OldValue: `{Id="n2" type="command" config=map[command:echo 2]}`, NewValue: "null"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			desired := planWorkflow("wf")
			tt.mutate(desired)

			got := ComputeFieldDiffs(planWorkflow("wf"), desired)

			if len(got) != 1 {
				t.Fatalf("got %d diffs %+v, want exactly %+v", len(got), got, tt.want)
			}
			if got[0] != tt.want {
				t.Errorf("got %+v, want %+v", got[0], tt.want)
			}
		})
	}

	t.Run("trigger added from nil", func(t *testing.T) {
		current := planWorkflow("wf")
		current.Trigger = nil

		got := ComputeFieldDiffs(current, planWorkflow("wf"))

		want := FieldDiff{Path: "trigger", OldValue: "null", NewValue: "(present)"}
		if len(got) != 1 || got[0] != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("identical workflows", func(t *testing.T) {
		if got := ComputeFieldDiffs(planWorkflow("wf"), planWorkflow("wf")); len(got) != 0 {
			t.Errorf("expected no diffs, got %+v", got)
		}
	})
}

// captureStdout runs fn and returns what it printed on stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = orig }()

	fn()
	w.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestPrintDetailedPlan(t *testing.T) {
	t.Run("no changes", func(t *testing.T) {
		out := captureStdout(t, func() { PrintDetailedPlan(nil) })
		if !strings.Contains(out, "No changes.") {
			t.Errorf("got %q", out)
		}
	})

	t.Run("summary counts", func(t *testing.T) {
		changed := planWorkflow("upd")
		changed.Name = "renamed"
		plan := runPlan(
			[]*pb.Workflow{planWorkflow("upd"), planWorkflow("del")},
			[]*pb.Workflow{changed, planWorkflow("add")},
		)

		out := captureStdout(t, func() { PrintDetailedPlan(plan.Changes) })

		for _, want := range []string{
			"workflow.add will be created",
			"workflow.upd will be updated in-place",
			"workflow.del will be destroyed",
			"1 to add, 1 to change, 1 to destroy.",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("output misses %q:\n%s", want, out)
			}
		}
	})
}
