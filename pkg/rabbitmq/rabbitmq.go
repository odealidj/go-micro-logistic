package rabbitmq

import (
	"encoding/json"
	"fmt"
	"go-micro-logistic/pkg/logger"
	"github.com/streadway/amqp"
	"go.uber.org/zap"
)

type RabbitMQ struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

func Connect(url string) (*RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open a channel: %w", err)
	}

	return &RabbitMQ{
		Conn:    conn,
		Channel: ch,
	}, nil
}

func (r *RabbitMQ) Publish(exchange, routingKey, traceID string, body interface{}) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}

	err = r.Channel.Publish(
		exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        payload,
			Headers: amqp.Table{
				"trace_id": traceID,
			},
		})
	if err != nil {
		return err
	}

	logger.WithTrace(traceID).Info("Message published", zap.String("exchange", exchange), zap.String("routingKey", routingKey))
	return nil
}

func (r *RabbitMQ) Close() {
	if r.Channel != nil {
		r.Channel.Close()
	}
	if r.Conn != nil {
		r.Conn.Close()
	}
}
