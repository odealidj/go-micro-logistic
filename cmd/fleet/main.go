package main

import (
	"go-micro-logistic/internal/fleet/delivery/grpc"
	"go-micro-logistic/internal/fleet/delivery/rabbitmq"
	"go-micro-logistic/internal/fleet/domain"
	"go-micro-logistic/internal/fleet/repository/postgres"
	"go-micro-logistic/internal/fleet/usecase"
	"go-micro-logistic/pb"
	"go-micro-logistic/pkg/logger"
	rmq "go-micro-logistic/pkg/rabbitmq"
	"net"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	googlegrpc "google.golang.org/grpc"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger.InitLogger()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "host=localhost user=postgres password=postgres dbname=logistic_fleet port=5433 sslmode=disable TimeZone=UTC"
	}
	db, err := gorm.Open(gormpostgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		logger.Log.Fatal("Failed to connect to DB", zap.Error(err))
	}

	db.AutoMigrate(&domain.Courier{}, &domain.Assignment{})

	repo := postgres.NewFleetRepository(db)
	uc := usecase.NewFleetUseCase(repo)

	rmqURL := os.Getenv("RABBITMQ_URL")
	if rmqURL == "" {
		rmqURL = "amqp://guest:guest@localhost:5673/"
	}
	rabbitMQ, err := rmq.Connect(rmqURL)
	if err == nil {
		defer rabbitMQ.Close()
		rabbitmq.StartWorkerPool(rabbitMQ, uc, 3)
	}

	go func() {
		lis, err := net.Listen("tcp", ":50052")
		if err != nil {
			logger.Log.Fatal("Failed to listen for gRPC", zap.Error(err))
		}
		grpcServer := googlegrpc.NewServer()
		grpcHandler := grpc.NewGrpcFleetHandler(uc)
		pb.RegisterFleetServiceServer(grpcServer, grpcHandler)
		logger.Log.Info("Starting Fleet gRPC server on port 50052")
		if err := grpcServer.Serve(lis); err != nil {
			logger.Log.Fatal("Failed to serve gRPC", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
}
