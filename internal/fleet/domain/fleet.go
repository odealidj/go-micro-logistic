package domain

import (
	"time"
)

type Courier struct {
	ID        string    `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name      string    `json:"name"`
	Status    string    `json:"status"` // AVAILABLE, ON_DUTY
	CreatedAt time.Time `json:"created_at"`
}

type Assignment struct {
	ID         string    `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ShipmentID string    `json:"shipment_id" gorm:"type:uuid;uniqueIndex"`
	CourierID  string    `json:"courier_id" gorm:"type:uuid"`
	Status     string    `json:"status"` // ASSIGNED, COMPLETED
	AssignedAt time.Time `json:"assigned_at"`
}

type FleetRepository interface {
	GetAvailableCouriers() ([]Courier, error)
	AssignCourier(shipmentID, courierID string) error
}

type FleetUseCase interface {
	CheckAvailability() (bool, int, error)
	ProcessAssignment(shipmentID string) error
}
