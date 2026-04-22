package usecase

import (
	"errors"
	"strings"
	"go-micro-logistic/internal/fleet/domain"
)

type fleetUseCase struct {
	repo domain.FleetRepository
}

func NewFleetUseCase(repo domain.FleetRepository) domain.FleetUseCase {
	return &fleetUseCase{repo: repo}
}

func (u *fleetUseCase) CheckAvailability() (bool, int, error) {
	couriers, err := u.repo.GetAvailableCouriers()
	if err != nil {
		return false, 0, err
	}
	return len(couriers) > 0, len(couriers), nil
}

func (u *fleetUseCase) ProcessAssignment(shipmentID string) error {
	couriers, err := u.repo.GetAvailableCouriers()
	if err != nil {
		return err
	}
	if len(couriers) == 0 {
		return errors.New("no available couriers")
	}
	err = u.repo.AssignCourier(shipmentID, couriers[0].ID)
	if err != nil && strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
		return nil
	}
	return err
}
