package grpc

import (
	"context"
	"go-micro-logistic/internal/fleet/domain"
	"go-micro-logistic/pb"
)

type GrpcFleetHandler struct {
	pb.UnimplementedFleetServiceServer
	usecase domain.FleetUseCase
}

func NewGrpcFleetHandler(uc domain.FleetUseCase) *GrpcFleetHandler {
	return &GrpcFleetHandler{usecase: uc}
}

func (h *GrpcFleetHandler) CheckCourierAvailability(ctx context.Context, req *pb.CheckCourierRequest) (*pb.CheckCourierResponse, error) {
	isAvailable, _, err := h.usecase.CheckAvailability()
	if err != nil {
		return &pb.CheckCourierResponse{IsAvailable: false}, nil
	}
	return &pb.CheckCourierResponse{IsAvailable: isAvailable}, nil
}
