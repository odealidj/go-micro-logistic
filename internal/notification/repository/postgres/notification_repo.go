package postgres

import (
	"go-micro-logistic/internal/notification/domain"
	"gorm.io/gorm"
)

type notificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) domain.NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) Create(log *domain.NotificationLog) error {
	return r.db.Create(log).Error
}
