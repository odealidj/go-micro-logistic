package grpc_client

import (
	"context"
	"go-micro-logistic/internal/shipment/domain"
	"go-micro-logistic/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type grpcClient struct {
	userClient  pb.UserServiceClient
	fleetClient pb.FleetServiceClient
}

func NewGrpcClient(userTarget, fleetTarget string) (domain.GrpcClient, error) {
	userConn, err := grpc.Dial(userTarget, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	fleetConn, err := grpc.Dial(fleetTarget, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &grpcClient{
		userClient:  pb.NewUserServiceClient(userConn),
		fleetClient: pb.NewFleetServiceClient(fleetConn),
	}, nil
}

func (c *grpcClient) ValidateUser(ctx context.Context, token string) (bool, string, error) {
	resp, err := c.userClient.ValidateUser(ctx, &pb.ValidateUserRequest{Token: token})
	if err != nil {
		return false, "", err
	}
	return resp.IsValid, resp.UserId, nil
}

func (c *grpcClient) CheckFleetAvailability(ctx context.Context) (bool, error) {
	resp, err := c.fleetClient.CheckCourierAvailability(ctx, &pb.CheckCourierRequest{})
	if err != nil {
		return false, err
	}
	return resp.IsAvailable, nil
}
