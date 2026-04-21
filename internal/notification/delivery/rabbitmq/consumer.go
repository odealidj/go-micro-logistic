package rabbitmq

import (
	"context"
	"encoding/json"
	"go-micro-logistic/internal/notification/domain"
	"go-micro-logistic/pkg/logger"
	"go-micro-logistic/pkg/rabbitmq"
	"go.uber.org/zap"
)

type ShipmentEvent struct {
	ShipmentID string `json:"shipment_id"`
	UserID     string `json:"user_id"`
}

func StartWorkerPool(rmq *rabbitmq.RabbitMQ, uc domain.NotificationUseCase, numWorkers int) {
	queueName := "notification.shipment_created"

	q, err := rmq.Channel.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		logger.Log.Fatal("Failed to declare queue", zap.Error(err))
	}

	msgs, err := rmq.Channel.Consume(q.Name, "notification_consumer", false, false, false, false, nil)
	if err != nil {
		logger.Log.Fatal("Failed to register consumer", zap.Error(err))
	}

	logger.Log.Info("Starting Notification Worker Pool", zap.Int("workers", numWorkers))

	for i := 1; i <= numWorkers; i++ {
		go func(workerID int) {
			for d := range msgs {
				traceID := ""
				if d.Headers != nil && d.Headers["trace_id"] != nil {
					traceID = d.Headers["trace_id"].(string)
				}

				var event ShipmentEvent
				if err := json.Unmarshal(d.Body, &event); err != nil {
					d.Nack(false, false)
					continue
				}

				go func(evt ShipmentEvent, tID string) {
					err := uc.SendNotification(context.Background(), evt.UserID, "tracking.ready", "Your shipment tracking is ready.")
					if err != nil {
						logger.WithTrace(tID).Error("Failed to send notification", zap.Error(err))
					} else {
						logger.WithTrace(tID).Info("Successfully sent notification", zap.String("shipment_id", evt.ShipmentID))
					}
				}(event, traceID)

				d.Ack(false)
			}
		}(i)
	}
}
