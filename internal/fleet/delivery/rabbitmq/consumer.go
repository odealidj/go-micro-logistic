package rabbitmq

import (
	"encoding/json"
	"go-micro-logistic/internal/fleet/domain"
	"go-micro-logistic/pkg/logger"
	"go-micro-logistic/pkg/rabbitmq"
	"go.uber.org/zap"
)

type ShipmentCreatedEvent struct {
	ShipmentID string `json:"shipment_id"`
}

func StartWorkerPool(rmq *rabbitmq.RabbitMQ, uc domain.FleetUseCase, numWorkers int) {
	queueName := "fleet.shipment_assignment"

	q, err := rmq.Channel.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		logger.Log.Fatal("Failed to declare queue", zap.Error(err))
	}

	msgs, err := rmq.Channel.Consume(q.Name, "fleet_consumer", false, false, false, false, nil)
	if err != nil {
		logger.Log.Fatal("Failed to register consumer", zap.Error(err))
	}

	for i := 1; i <= numWorkers; i++ {
		go func() {
			for d := range msgs {
				var event ShipmentCreatedEvent
				if err := json.Unmarshal(d.Body, &event); err != nil {
					d.Nack(false, false)
					continue
				}

				if err := uc.ProcessAssignment(event.ShipmentID); err != nil {
					d.Nack(false, true)
					continue
				}

				d.Ack(false)
			}
		}()
	}
}
