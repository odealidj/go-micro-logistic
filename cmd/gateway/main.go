package main

import (
	"go-micro-logistic/pkg/logger"
	"net/url"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

func main() {
	logger.InitLogger()

	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())

	urlUser, _ := url.Parse(getEnv("USER_SERVICE_URL", "http://localhost:8081"))
	urlShipment, _ := url.Parse(getEnv("SHIPMENT_SERVICE_URL", "http://localhost:8082"))
	urlTracking, _ := url.Parse(getEnv("TRACKING_SERVICE_URL", "http://localhost:8084"))

	setupProxy(e, "/api/users", urlUser)
	setupProxy(e, "/api/shipments", urlShipment)
	setupProxy(e, "/api/trackings", urlTracking)

	port := getEnv("PORT", "8000")
	logger.Log.Info("Starting API Gateway", zap.String("port", port))
	e.Logger.Fatal(e.Start(":" + port))
}

func setupProxy(e *echo.Echo, prefix string, target *url.URL) {
	g := e.Group(prefix)
	g.Use(middleware.ProxyWithConfig(middleware.ProxyConfig{
		Balancer: middleware.NewRoundRobinBalancer([]*middleware.ProxyTarget{
			{URL: target},
		}),
	}))
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
