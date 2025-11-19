package main

import (
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Queue struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func InitQueue(rabbitmqURL string) (*Queue, error) {
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@localhost:5672/"
	}

	conn, err := amqp.Dial(rabbitmqURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	// Declare exchange
	err = ch.ExchangeDeclare(
		"orders", // exchange name
		"topic",  // type
		true,     // durable
		false,    // auto-deleted
		false,    // internal
		false,    // no-wait
		nil,      // arguments
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare exchange: %w", err)
	}

	return &Queue{conn: conn, ch: ch}, nil
}

func (q *Queue) Close() {
	if q.ch != nil {
		q.ch.Close()
	}
	if q.conn != nil {
		q.conn.Close()
	}
}

func (q *Queue) PublishOrderCreated(orderID int64, userID string, items []OrderItem) error {
	event := map[string]interface{}{
		"event":   "order.created",
		"order_id": orderID,
		"user_id": userID,
		"items":   items,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	err = q.ch.Publish(
		"orders",           // exchange
		"order.created",    // routing key
		false,              // mandatory
		false,              // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	log.Printf("📤 Published order.created event for order %d", orderID)
	return nil
}

