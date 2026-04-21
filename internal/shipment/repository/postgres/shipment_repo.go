package postgres

import (
	"go-micro-logistic/internal/shipment/domain"
	"gorm.io/gorm"
)

type shipmentRepository struct {
	db *gorm.DB
}

func NewShipmentRepository(db *gorm.DB) domain.ShipmentRepository {
	return &shipmentRepository{db: db}
}

func (r *shipmentRepository) Create(shipment *domain.Shipment) error {
	return r.db.Create(shipment).Error
}

func (r *shipmentRepository) GetByID(id string) (*domain.Shipment, error) {
	var shipment domain.Shipment
	err := r.db.Where("id = ?", id).First(&shipment).Error
	if err != nil {
		return nil, err
	}
	return &shipment, nil
}
