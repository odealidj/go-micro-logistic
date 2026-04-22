package usecase

import (
	"go-micro-logistic/internal/tracking/domain"
	"context"
	"fmt"
	"strings"
	"time"
)

type trackingUseCase struct {
	repo domain.TrackingRepository
}

func NewTrackingUseCase(repo domain.TrackingRepository) domain.TrackingUseCase {
	return &trackingUseCase{repo: repo}
}

func (u *trackingUseCase) CreateTracking(ctx context.Context, shipmentID string) error {
	trackingNumber := fmt.Sprintf("TRK-%d", time.Now().UnixNano())
	
	tracking := &domain.Tracking{
		ShipmentID:     shipmentID,
		TrackingNumber: trackingNumber,
		Status:         "CREATED",
		CreatedAt:      time.Now(),
	}

	err := u.repo.Create(tracking)
	if err != nil && strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
		// Log and ignore to satisfy idempotency
		return nil
	}
	return err
}

func (u *trackingUseCase) GetTracking(ctx context.Context, trackingNumber string) (*domain.Tracking, error) {
	return u.repo.GetByTrackingNumber(trackingNumber)
}

func (u *trackingUseCase) UpdateTrackingStatus(ctx context.Context, trackingNumber string, status string, locationName string, lat, lon float64, desc string) error {
	tracking, err := u.repo.GetByTrackingNumber(trackingNumber)
	if err != nil {
		return err
	}
	
	tracking.Status = status
	if err := u.repo.Update(tracking); err != nil {
		return err
	}
	
	history := &domain.TrackingHistory{
		TrackingID:   tracking.ID,
		LocationName: locationName,
		Latitude:     lat,
		Longitude:    lon,
		Description:  desc,
		Timestamp:    time.Now(),
	}

	return u.repo.AddHistory(history)
}
