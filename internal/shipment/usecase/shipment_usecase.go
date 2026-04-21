package usecase

import (
	"context"
	"errors"
	"go-micro-logistic/internal/shipment/domain"
	"go-micro-logistic/pkg/logger"
	"go-micro-logistic/pkg/rabbitmq"
)

type shipmentUseCase struct {
	repo       domain.ShipmentRepository
	grpcClient domain.GrpcClient
	rmq        *rabbitmq.RabbitMQ
}

func NewShipmentUseCase(repo domain.ShipmentRepository, grpcClient domain.GrpcClient, rmq *rabbitmq.RabbitMQ) domain.ShipmentUseCase {
	return &shipmentUseCase{repo: repo, grpcClient: grpcClient, rmq: rmq}
}

func (u *shipmentUseCase) CreateShipment(ctx context.Context, token, senderName, receiverName, receiverAddress string, weight float64, traceID string) (*domain.Shipment, error) {
	_ = logger.WithTrace(traceID)

	isValid, userID, err := u.grpcClient.ValidateUser(ctx, token)
	if err != nil || !isValid {
		return nil, errors.New("unauthorized: invalid token")
	}

	isAvailable, err := u.grpcClient.CheckFleetAvailability(ctx)
	if err != nil || !isAvailable {
		return nil, errors.New("no couriers available")
	}

	shipment := &domain.Shipment{
		UserID:          userID,
		SenderName:      senderName,
		ReceiverName:    receiverName,
		ReceiverAddress: receiverAddress,
		Weight:          weight,
		Status:          "CREATED",
	}

	if err := u.repo.Create(shipment); err != nil {
		return nil, err
	}

	eventPayload := map[string]interface{}{
		"shipment_id": shipment.ID,
		"user_id":     shipment.UserID,
	}

	u.rmq.Publish("", "fleet.shipment_assignment", traceID, eventPayload)
	u.rmq.Publish("", "tracking.shipment_created", traceID, eventPayload)
	u.rmq.Publish("", "notification.shipment_created", traceID, eventPayload)

	return shipment, nil
}
