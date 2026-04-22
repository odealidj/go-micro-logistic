package main

import (
	"fmt"
	"go-micro-logistic/internal/shipment/delivery/grpc_client"
	"go-micro-logistic/internal/shipment/delivery/http"
	"go-micro-logistic/internal/shipment/domain"
	"go-micro-logistic/internal/shipment/repository/postgres"
	"go-micro-logistic/internal/shipment/usecase"
	"go-micro-logistic/pkg/logger"
	rmq "go-micro-logistic/pkg/rabbitmq"
	"go-micro-logistic/pkg/response"
	"os"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger.InitLogger()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "host=localhost user=postgres password=postgres dbname=logistic_shipment port=5433 sslmode=disable TimeZone=UTC"
	}
	db, err := gorm.Open(gormpostgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		logger.Log.Fatal("Failed to connect to Shipment DB", zap.Error(err))
	}

	db.AutoMigrate(&domain.Shipment{})

	repo := postgres.NewShipmentRepository(db)

	rmqURL := os.Getenv("RABBITMQ_URL")
	if rmqURL == "" {
		rmqURL = "amqp://guest:guest@localhost:5673/"
	}
	rabbitMQ, err := rmq.Connect(rmqURL)
	if err != nil {
		logger.Log.Fatal("Failed to connect to RabbitMQ", zap.Error(err))
	}
	defer rabbitMQ.Close()

	userGrpcURL := os.Getenv("USER_SERVICE_GRPC_URL")
	if userGrpcURL == "" {
		userGrpcURL = "localhost:50051"
	}
	fleetGrpcURL := os.Getenv("FLEET_SERVICE_GRPC_URL")
	if fleetGrpcURL == "" {
		fleetGrpcURL = "localhost:50052"
	}

	grpcClient, err := grpc_client.NewGrpcClient(userGrpcURL, fleetGrpcURL)
	if err != nil {
		logger.Log.Fatal("Failed to init gRPC client", zap.Error(err))
	}

	uc := usecase.NewShipmentUseCase(repo, grpcClient, rabbitMQ)

	e := echo.New()
	e.Use(middleware.Recover())

	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			traceID := c.Request().Header.Get("X-Trace-ID")
			if traceID == "" {
				traceID = fmt.Sprintf("req-%d", time.Now().UnixNano())
			}
			c.Set("trace_id", traceID)
			return next(c)
		}
	})

	api := e.Group("/api/shipments")
	api.GET("/health", func(c echo.Context) error {
		return response.SuccessResponse(c, 200, "Shipment Service Healthy", nil, "")
	})
	http.NewShipmentHandler(api, uc)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	e.Logger.Fatal(e.Start(":" + port))
}
