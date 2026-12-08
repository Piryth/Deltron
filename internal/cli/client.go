package cli

import (
	"context"
	"errors"
	"fmt"

	pb "piryth/ias/api/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// listRemoteWorkflows fetches the workflows deployed on the IAS server at address.
func listRemoteWorkflows(ctx context.Context, address string) (*pb.ListResponse, error) {
	if address == "" {
		return nil, errors.New("no valid 'server.address' in the CUE configuration")
	}

	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("connecting to %s: %w", address, err)
	}
	defer conn.Close()

	res, err := pb.NewAutomateServiceClient(conn).ListWorkflows(ctx, &pb.ListRequest{})
	if err != nil {
		return nil, fmt.Errorf("listing workflows on %s: %w", address, err)
	}
	return res, nil
}
