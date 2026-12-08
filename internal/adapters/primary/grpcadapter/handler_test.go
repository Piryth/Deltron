package grpcadapter

import (
	"context"
	"errors"
	"testing"

	pb "piryth/ias/api/proto"
	"piryth/ias/internal/core/domain"
)

type fakeWorkflowService struct {
	workflows []domain.Workflow
	err       error
}

func (f *fakeWorkflowService) Apply(context.Context, domain.Workflow) error { return f.err }
func (f *fakeWorkflowService) Execute(context.Context, string) error        { return f.err }
func (f *fakeWorkflowService) Delete(context.Context, string) error         { return f.err }
func (f *fakeWorkflowService) ReconcileTriggers(context.Context) error      { return f.err }
func (f *fakeWorkflowService) List(context.Context) ([]domain.Workflow, error) {
	return f.workflows, f.err
}

func TestHandlerListWorkflows(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &fakeWorkflowService{workflows: []domain.Workflow{sampleDomainWorkflow()}}
		res, err := NewHandler(svc).ListWorkflows(context.Background(), &pb.ListRequest{})
		if err != nil {
			t.Fatal(err)
		}
		if !res.GetSuccess() {
			t.Errorf("Success must be true when the service succeeds, message %q", res.GetMessage())
		}
		if len(res.GetWorkflows()) != 1 || res.GetWorkflows()[0].GetId() != "wf-1" {
			t.Errorf("unexpected workflows %v", res.GetWorkflows())
		}
	})

	t.Run("empty", func(t *testing.T) {
		res, err := NewHandler(&fakeWorkflowService{}).ListWorkflows(context.Background(), &pb.ListRequest{})
		if err != nil {
			t.Fatal(err)
		}
		if !res.GetSuccess() || len(res.GetWorkflows()) != 0 {
			t.Errorf("got %v", res)
		}
	})

	t.Run("service error", func(t *testing.T) {
		svc := &fakeWorkflowService{err: errors.New("db down")}
		res, err := NewHandler(svc).ListWorkflows(context.Background(), &pb.ListRequest{})
		if err != nil {
			t.Fatal(err)
		}
		if res.GetSuccess() || res.GetMessage() != "db down" {
			t.Errorf("got success=%v message=%q", res.GetSuccess(), res.GetMessage())
		}
	})
}
