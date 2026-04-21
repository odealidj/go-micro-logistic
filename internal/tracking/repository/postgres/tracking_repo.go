package postgres

import (
	"go-micro-logistic/internal/tracking/domain"
	"gorm.io/gorm"
)

type trackingRepository struct {
	db *gorm.DB
}

func NewTrackingRepository(db *gorm.DB) domain.TrackingRepository {
	return &trackingRepository{db: db}
}

func (r *trackingRepository) Create(tracking *domain.Tracking) error {
	return r.db.Create(tracking).Error
}

func (r *trackingRepository) GetByTrackingNumber(trackingNumber string) (*domain.Tracking, error) {
	var tracking domain.Tracking
	err := r.db.Preload("Histories").Where("tracking_number = ?", trackingNumber).First(&tracking).Error
	if err != nil {
		return nil, err
	}
	return &tracking, nil
}

func (r *trackingRepository) Update(tracking *domain.Tracking) error {
	return r.db.Save(tracking).Error
}

func (r *trackingRepository) AddHistory(history *domain.TrackingHistory) error {
	return r.db.Create(history).Error
}
