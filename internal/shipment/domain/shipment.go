package domain

import (
	"context"
	"time"
)

type Shipment struct {
	ID              string    `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID          string    `json:"user_id"`
	SenderName      string    `json:"sender_name"`
	ReceiverName    string    `json:"receiver_name"`
	ReceiverAddress string    `json:"receiver_address"`
	Weight          float64   `json:"weight"`
	Status          string    `json:"status"` // CREATED, ASSIGNED
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type ShipmentRepository interface {
	Create(shipment *Shipment) error
	GetByID(id string) (*Shipment, error)
}

type GrpcClient interface {
	ValidateUser(ctx context.Context, token string) (bool, string, error)
	CheckFleetAvailability(ctx context.Context) (bool, error)
}

type ShipmentUseCase interface {
	CreateShipment(ctx context.Context, token, senderName, receiverName, receiverAddress string, weight float64, traceID string) (*Shipment, error)
}
