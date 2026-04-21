package grpc

import (
	"context"
	"go-micro-logistic/internal/user/domain"
	"go-micro-logistic/pb"
)

type GrpcUserHandler struct {
	pb.UnimplementedUserServiceServer
	usecase domain.UserUseCase
}

func NewGrpcUserHandler(uc domain.UserUseCase) *GrpcUserHandler {
	return &GrpcUserHandler{usecase: uc}
}

func (h *GrpcUserHandler) ValidateUser(ctx context.Context, req *pb.ValidateUserRequest) (*pb.ValidateUserResponse, error) {
	isValid, userID, role, err := h.usecase.ValidateToken(ctx, req.Token)
	if err != nil {
		return &pb.ValidateUserResponse{IsValid: false}, nil
	}

	return &pb.ValidateUserResponse{
		IsValid: isValid,
		UserId:  userID,
		Role:    role,
	}, nil
}
