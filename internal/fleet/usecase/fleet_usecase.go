package usecase

import (
	"errors"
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
	return u.repo.AssignCourier(shipmentID, couriers[0].ID)
}
