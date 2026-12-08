package cli

import (
	"context"
	"reflect"
	"strings"
	"testing"

	pb "piryth/ias/api/proto"

	"google.golang.org/grpc"
)

// fakeClient records the RPCs of the apply phase. Workflows whose ID is in
// reject are refused by the server.
type fakeClient struct {
	pb.AutomateServiceClient
	calls  []string
	reject map[string]bool
}

func (f *fakeClient) ApplyWorkflow(_ context.Context, req *pb.ApplyRequest, _ ...grpc.CallOption) (*pb.ApplyResponse, error) {
	id := req.GetWorkflow().GetId()
	f.calls = append(f.calls, "apply:"+id)
	return &pb.ApplyResponse{Success: !f.reject[id], Message: "rejected"}, nil
}

func (f *fakeClient) DeleteWorkflow(_ context.Context, req *pb.DeleteRequest, _ ...grpc.CallOption) (*pb.DeleteResponse, error) {
	f.calls = append(f.calls, "delete:"+req.GetId())
	return &pb.DeleteResponse{Success: !f.reject[req.GetId()], Message: "rejected"}, nil
}

func TestExecutePlan(t *testing.T) {
	changed := planWorkflow("upd")
	changed.Name = "renamed"
	plan := runPlan(
		[]*pb.Workflow{planWorkflow("upd"), planWorkflow("del"), planWorkflow("same")},
		[]*pb.Workflow{changed, planWorkflow("add"), planWorkflow("same")},
	)

	t.Run("sends only the changes", func(t *testing.T) {
		client := &fakeClient{}
		var failed int
		captureStdout(t, func() { failed = executePlan(context.Background(), client, plan.Changes) })

		want := []string{"apply:add", "delete:del", "apply:upd"}
		if !reflect.DeepEqual(client.calls, want) {
			t.Errorf("calls = %v, want %v", client.calls, want)
		}
		if failed != 0 {
			t.Errorf("failed = %d, want 0", failed)
		}
	})

	t.Run("keeps going after a failure", func(t *testing.T) {
		client := &fakeClient{reject: map[string]bool{"add": true}}
		var failed int
		out := captureStdout(t, func() { failed = executePlan(context.Background(), client, plan.Changes) })

		if len(client.calls) != 3 {
			t.Errorf("calls = %v, want all 3 changes attempted", client.calls)
		}
		if failed != 1 {
			t.Errorf("failed = %d, want 1", failed)
		}
		if !strings.Contains(out, "2 succeeded, 1 failed") {
			t.Errorf("output misses the summary:\n%s", out)
		}
	})
}

func TestConfirm(t *testing.T) {
	for input, want := range map[string]bool{
		"yes\n": true,
		"yes":   true,
		"y\n":   false,
		"\n":    false,
		"":      false,
	} {
		var got bool
		captureStdout(t, func() { got = confirm(strings.NewReader(input)) })
		if got != want {
			t.Errorf("confirm(%q) = %v, want %v", input, got, want)
		}
	}
}
