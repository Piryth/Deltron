package grpcadapter

import (
	"reflect"
	"testing"

	"piryth/ias/internal/core/domain"
)

func sampleDomainWorkflow() domain.Workflow {
	return domain.Workflow{
		ID:          "wf-1",
		Name:        "echo",
		Description: "prints hello",
		Trigger:     domain.Trigger{Type: "cron", Config: map[string]string{"schedule": "* * * * *"}},
		Graph: domain.Graph{
			Entrypoint: "n1",
			Nodes: map[string]domain.Node{
				"n1": {ID: "n1", Type: "command", OnSuccess: "n2", Config: map[string]string{"command": "echo hello"}},
				"n2": {ID: "n2", Type: "command", Config: map[string]string{"command": "echo done"}},
			},
		},
	}
}

func TestMapperRoundTrip(t *testing.T) {
	want := sampleDomainWorkflow()

	got := ToDomainWorkflow(ToProtoWorkflow(want))

	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip mismatch:\n got  %+v\n want %+v", got, want)
	}
}

func TestToProtoWorkflow(t *testing.T) {
	pbWf := ToProtoWorkflow(sampleDomainWorkflow())

	if pbWf.GetId() != "wf-1" || pbWf.GetName() != "echo" || pbWf.GetDescription() != "prints hello" {
		t.Errorf("scalar fields not mapped: %v", pbWf)
	}
	if pbWf.GetTrigger().GetType() != "cron" || pbWf.GetTrigger().GetConfig()["schedule"] != "* * * * *" {
		t.Errorf("trigger not mapped: %v", pbWf.GetTrigger())
	}
	if pbWf.GetGraph().GetEntrypoint() != "n1" || len(pbWf.GetGraph().GetNodes()) != 2 {
		t.Errorf("graph not mapped: %v", pbWf.GetGraph())
	}
}

func TestToDomainWorkflowNil(t *testing.T) {
	if got := ToDomainWorkflow(nil); !reflect.DeepEqual(got, domain.Workflow{}) {
		t.Errorf("nil input must give a zero workflow, got %+v", got)
	}
}
