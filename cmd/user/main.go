package main

import (
	"fmt"
	"go-micro-logistic/internal/user/delivery/grpc"
	"go-micro-logistic/internal/user/delivery/http"
	"go-micro-logistic/internal/user/domain"
	"go-micro-logistic/internal/user/repository/postgres"
	"go-micro-logistic/internal/user/usecase"
	"go-micro-logistic/pb"
	"go-micro-logistic/pkg/logger"
	"go-micro-logistic/pkg/response"
	"net"
	"os"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	googlegrpc "google.golang.org/grpc"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger.InitLogger()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "host=localhost user=postgres password=postgres dbname=logistic_user port=5433 sslmode=disable TimeZone=UTC"
	}
	db, err := gorm.Open(gormpostgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		logger.Log.Fatal("Failed to connect to User Database", zap.Error(err))
	}

	db.AutoMigrate(&domain.User{})

	repo := postgres.NewUserRepository(db)
	uc := usecase.NewUserUseCase(repo)

	// gRPC Server
	go func() {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			logger.Log.Fatal("Failed to listen for gRPC", zap.Error(err))
		}
		grpcServer := googlegrpc.NewServer()
		grpcHandler := grpc.NewGrpcUserHandler(uc)
		pb.RegisterUserServiceServer(grpcServer, grpcHandler)
		logger.Log.Info("Starting User gRPC server on port 50051")
		if err := grpcServer.Serve(lis); err != nil {
			logger.Log.Fatal("Failed to serve gRPC", zap.Error(err))
		}
	}()

	// HTTP Server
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

	api := e.Group("/api/users")
	api.GET("/health", func(c echo.Context) error {
		return response.SuccessResponse(c, 200, "User Service Healthy", nil, "")
	})
	http.NewUserHandler(api, uc)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	e.Logger.Fatal(e.Start(":" + port))
}
