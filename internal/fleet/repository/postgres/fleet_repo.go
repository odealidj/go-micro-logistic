package postgres

import (
	"go-micro-logistic/internal/fleet/domain"
	"gorm.io/gorm"
	"time"
)

type fleetRepository struct {
	db *gorm.DB
}

func NewFleetRepository(db *gorm.DB) domain.FleetRepository {
	return &fleetRepository{db: db}
}

func (r *fleetRepository) GetAvailableCouriers() ([]domain.Courier, error) {
	var couriers []domain.Courier
	err := r.db.Where("status = ?", "AVAILABLE").Find(&couriers).Error
	return couriers, err
}

func (r *fleetRepository) AssignCourier(shipmentID, courierID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.Courier{}).Where("id = ?", courierID).Update("status", "ON_DUTY").Error; err != nil {
			return err
		}
		assignment := &domain.Assignment{
			ShipmentID: shipmentID,
			CourierID:  courierID,
			Status:     "ASSIGNED",
			AssignedAt: time.Now(),
		}
		if err := tx.Create(assignment).Error; err != nil {
			return err
		}
		return nil
	})
}
