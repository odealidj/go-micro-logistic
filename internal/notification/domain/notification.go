package domain

import (
	"context"
	"time"
)

type NotificationLog struct {
	ID        string    `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Recipient string    `json:"recipient"`
	EventType string    `json:"event_type"`
	Status    string    `json:"status"`
	Message   string    `json:"message" gorm:"type:text"`
	SentAt    time.Time `json:"sent_at"`
}

type NotificationRepository interface {
	Create(log *NotificationLog) error
}

type NotificationUseCase interface {
	SendNotification(ctx context.Context, recipient string, eventType string, message string) error
}
