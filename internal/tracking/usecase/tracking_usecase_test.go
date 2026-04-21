package usecase_test

import (
	"context"
	"errors"
	"go-micro-logistic/internal/tracking/domain"
	"go-micro-logistic/internal/tracking/usecase"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockTrackingRepository struct {
	mock.Mock
}

func (m *MockTrackingRepository) Create(tracking *domain.Tracking) error {
	args := m.Called(tracking)
	return args.Error(0)
}

func (m *MockTrackingRepository) GetByTrackingNumber(trackingNumber string) (*domain.Tracking, error) {
	args := m.Called(trackingNumber)
	if args.Get(0) != nil {
		return args.Get(0).(*domain.Tracking), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockTrackingRepository) Update(tracking *domain.Tracking) error {
	args := m.Called(tracking)
	return args.Error(0)
}

func (m *MockTrackingRepository) AddHistory(history *domain.TrackingHistory) error {
	args := m.Called(history)
	return args.Error(0)
}

func TestCreateTracking(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	uc := usecase.NewTrackingUseCase(mockRepo)

	shipmentID := "shipment-123"

	mockRepo.On("Create", mock.AnythingOfType("*domain.Tracking")).Return(nil)

	err := uc.CreateTracking(context.Background(), shipmentID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUpdateTrackingStatus(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	uc := usecase.NewTrackingUseCase(mockRepo)

	trackingNum := "TRK-12345"
	existingTracking := &domain.Tracking{
		ID:             "trk-uuid",
		ShipmentID:     "shipment-uuid",
		TrackingNumber: trackingNum,
		Status:         "CREATED",
	}

	mockRepo.On("GetByTrackingNumber", trackingNum).Return(existingTracking, nil)
	mockRepo.On("Update", mock.AnythingOfType("*domain.Tracking")).Return(nil)
	mockRepo.On("AddHistory", mock.AnythingOfType("*domain.TrackingHistory")).Return(nil)

	err := uc.UpdateTrackingStatus(context.Background(), trackingNum, "IN_TRANSIT", "Jakarta", -6.2, 106.8, "Arrived at sorting center")

	assert.NoError(t, err)
	assert.Equal(t, "IN_TRANSIT", existingTracking.Status)
	mockRepo.AssertExpectations(t)
}

func TestUpdateTrackingStatus_NotFound(t *testing.T) {
	mockRepo := new(MockTrackingRepository)
	uc := usecase.NewTrackingUseCase(mockRepo)

	trackingNum := "TRK-INVALID"

	mockRepo.On("GetByTrackingNumber", trackingNum).Return(nil, errors.New("not found"))

	err := uc.UpdateTrackingStatus(context.Background(), trackingNum, "IN_TRANSIT", "Jakarta", -6.2, 106.8, "Arrived at sorting center")

	assert.Error(t, err)
	assert.Equal(t, "not found", err.Error())
	mockRepo.AssertExpectations(t)
}
