package main

import (
	"go-micro-logistic/internal/notification/delivery/rabbitmq"
	"go-micro-logistic/internal/notification/domain"
	"go-micro-logistic/internal/notification/repository/postgres"
	"go-micro-logistic/internal/notification/usecase"
	"go-micro-logistic/pkg/logger"
	rmq "go-micro-logistic/pkg/rabbitmq"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger.InitLogger()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "host=localhost user=postgres password=postgres dbname=logistic_notification port=5433 sslmode=disable TimeZone=UTC"
	}
	db, err := gorm.Open(gormpostgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		logger.Log.Fatal("Failed to connect to Notification Database", zap.Error(err))
	}

	err = db.AutoMigrate(&domain.NotificationLog{})
	if err != nil {
		logger.Log.Fatal("Failed to auto migrate", zap.Error(err))
	}

	rmqURL := os.Getenv("RABBITMQ_URL")
	if rmqURL == "" {
		rmqURL = "amqp://guest:guest@localhost:5673/"
	}
	rabbitMQ, err := rmq.Connect(rmqURL)
	if err != nil {
		logger.Log.Fatal("Failed to connect to RabbitMQ", zap.Error(err))
	}
	defer rabbitMQ.Close()

	repo := postgres.NewNotificationRepository(db)
	uc := usecase.NewNotificationUseCase(repo)

	rabbitmq.StartWorkerPool(rabbitMQ, uc, 3)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("Gracefully shutting down Notification Service...")
}
