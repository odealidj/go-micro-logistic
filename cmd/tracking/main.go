package main

import (
	"go-micro-logistic/internal/tracking/delivery/http"
	"go-micro-logistic/internal/tracking/delivery/rabbitmq"
	"go-micro-logistic/internal/tracking/domain"
	"go-micro-logistic/internal/tracking/repository/postgres"
	"go-micro-logistic/internal/tracking/usecase"
	"go-micro-logistic/pkg/logger"
	rmq "go-micro-logistic/pkg/rabbitmq"
	"go-micro-logistic/pkg/response"
	"context"
	"errors"
	"fmt"
	nethttp "net/http"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger.InitLogger()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "host=localhost user=postgres password=postgres dbname=logistic_tracking port=5433 sslmode=disable TimeZone=UTC"
	}
	db, err := gorm.Open(gormpostgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		logger.Log.Fatal("Failed to connect to Tracking Database", zap.Error(err))
	}

	err = db.AutoMigrate(&domain.Tracking{}, &domain.TrackingHistory{})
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

	repo := postgres.NewTrackingRepository(db)
	uc := usecase.NewTrackingUseCase(repo)

	rabbitmq.StartWorkerPool(rabbitMQ, uc, 3)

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

	api := e.Group("/api")
	
	api.GET("/health", func(c echo.Context) error {
		sqlDB, _ := db.DB()
		if err := sqlDB.Ping(); err != nil {
			return response.ErrorResponse(c, 500, "Database Unhealthy", "ERR_HEALTH", "")
		}
		return response.SuccessResponse(c, 200, "Tracking Service is Healthy", nil, "")
	})

	http.NewTrackingHandler(api, uc)

	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8084"
		}
		if err := e.Start(":" + port); err != nil && !errors.Is(err, nethttp.ErrServerClosed) {
			logger.Log.Fatal("Shutting down the server", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		logger.Log.Fatal("Server forced to shutdown", zap.Error(err))
	}
}
