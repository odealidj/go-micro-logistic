package usecase

import (
	"context"
	"go-micro-logistic/internal/notification/domain"
	"time"
)

type notificationUseCase struct {
	repo domain.NotificationRepository
}

func NewNotificationUseCase(repo domain.NotificationRepository) domain.NotificationUseCase {
	return &notificationUseCase{repo: repo}
}

func (u *notificationUseCase) SendNotification(ctx context.Context, recipient string, eventType string, message string) error {
	log := &domain.NotificationLog{
		Recipient: recipient,
		EventType: eventType,
		Status:    "SENT",
		Message:   message,
		SentAt:    time.Now(),
	}

	return u.repo.Create(log)
}
