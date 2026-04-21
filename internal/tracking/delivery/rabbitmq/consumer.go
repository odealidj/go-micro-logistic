package rabbitmq

import (
	"context"
	"encoding/json"
	"go-micro-logistic/internal/tracking/domain"
	"go-micro-logistic/pkg/logger"
	"go-micro-logistic/pkg/rabbitmq"
	"go.uber.org/zap"
)

type ShipmentCreatedEvent struct {
	ShipmentID string `json:"shipment_id"`
	UserID     string `json:"user_id"`
}

func StartWorkerPool(rmq *rabbitmq.RabbitMQ, uc domain.TrackingUseCase, numWorkers int) {
	queueName := "tracking.shipment_created"

	q, err := rmq.Channel.QueueDeclare(
		queueName, true, false, false, false, nil,
	)
	if err != nil {
		logger.Log.Fatal("Failed to declare queue", zap.Error(err))
	}

	msgs, err := rmq.Channel.Consume(
		q.Name, "tracking_consumer", false, false, false, false, nil,
	)
	if err != nil {
		logger.Log.Fatal("Failed to register consumer", zap.Error(err))
	}

	logger.Log.Info("Starting Tracking Worker Pool", zap.Int("workers", numWorkers))

	for i := 1; i <= numWorkers; i++ {
		go func(workerID int) {
			for d := range msgs {
				traceID := ""
				if d.Headers != nil && d.Headers["trace_id"] != nil {
					traceID = d.Headers["trace_id"].(string)
				}

				log := logger.WithTrace(traceID)
				var event ShipmentCreatedEvent
				if err := json.Unmarshal(d.Body, &event); err != nil {
					log.Error("Failed to unmarshal event", zap.Error(err))
					d.Nack(false, false)
					continue
				}

				err := uc.CreateTracking(context.Background(), event.ShipmentID)
				if err != nil {
					log.Error("Failed to create tracking", zap.Error(err))
					d.Nack(false, true)
					continue
				}

				log.Info("Successfully created tracking", zap.String("shipment_id", event.ShipmentID))
				d.Ack(false)
			}
		}(i)
	}
}
