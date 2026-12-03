package cli

import (
	"context"
	"net"
	"testing"
	"time"

	pb "piryth/ias/api/proto"

	"google.golang.org/grpc"
)

type fakeAutomateServer struct {
	pb.UnimplementedAutomateServiceServer
	res *pb.ListResponse
}

func (s *fakeAutomateServer) ListWorkflows(context.Context, *pb.ListRequest) (*pb.ListResponse, error) {
	return s.res, nil
}

// startFakeServer serves srv on a random local port and returns its address.
func startFakeServer(t *testing.T, srv pb.AutomateServiceServer) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := grpc.NewServer()
	pb.RegisterAutomateServiceServer(s, srv)
	go s.Serve(lis)
	t.Cleanup(s.Stop)
	return lis.Addr().String()
}

func TestListRemoteWorkflows(t *testing.T) {
	want := &pb.ListResponse{Success: true, Message: "success", Workflows: testWorkflows()}
	addr := startFakeServer(t, &fakeAutomateServer{res: want})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	got, err := listRemoteWorkflows(ctx, addr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.GetSuccess() || len(got.GetWorkflows()) != 2 {
		t.Errorf("got %v", got)
	}
}

func TestListRemoteWorkflowsErrors(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if _, err := listRemoteWorkflows(ctx, ""); err == nil {
		t.Error("empty address: expected an error")
	}

	// Nothing listens on this port: the call must fail instead of exiting.
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := lis.Addr().String()
	lis.Close()
	if _, err := listRemoteWorkflows(ctx, addr); err == nil {
		t.Error("unreachable server: expected an error")
	}
}
