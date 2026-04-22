package domain

import (
	"context"
	"time"
)

type Tracking struct {
	ID             string            `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ShipmentID     string            `json:"shipment_id" gorm:"type:uuid;uniqueIndex"`
	TrackingNumber string            `json:"tracking_number" gorm:"uniqueIndex"`
	Status         string            `json:"status"`
	CreatedAt      time.Time         `json:"created_at"`
	Histories      []TrackingHistory `json:"histories,omitempty" gorm:"foreignKey:TrackingID"`
}

type TrackingHistory struct {
	ID           string    `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	TrackingID   string    `json:"tracking_id" gorm:"type:uuid"`
	LocationName string    `json:"location_name"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	Description  string    `json:"description"`
	Timestamp    time.Time `json:"timestamp"`
}

type TrackingRepository interface {
	Create(tracking *Tracking) error
	GetByTrackingNumber(trackingNumber string) (*Tracking, error)
	Update(tracking *Tracking) error
	AddHistory(history *TrackingHistory) error
}

type TrackingUseCase interface {
	CreateTracking(ctx context.Context, shipmentID string) error
	GetTracking(ctx context.Context, trackingNumber string) (*Tracking, error)
	UpdateTrackingStatus(ctx context.Context, trackingNumber string, status string, locationName string, lat, lon float64, desc string) error
}
