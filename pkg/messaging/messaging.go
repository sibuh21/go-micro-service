package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Connection wraps the AMQP connection and channel
type Connection struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

// NewConnection initializes a new RabbitMQ connection and channel
func NewConnection(url string) (*Connection, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	return &Connection{
		Conn:    conn,
		Channel: ch,
	}, nil
}

// DeclareExchange sets up a topic exchange
func (c *Connection) DeclareExchange(name string) error {
	return c.Channel.ExchangeDeclare(
		name,    // name
		"topic", // type
		true,    // durable
		false,   // auto-deleted
		false,   // internal
		false,   // no-wait
		nil,     // arguments
	)
}

// Close cleans up RabbitMQ resources
func (c *Connection) Close() {
	if c.Channel != nil {
		c.Channel.Close()
	}
	if c.Conn != nil {
		c.Conn.Close()
	}
}

// Publisher handles sending events to RabbitMQ
type Publisher struct {
	conn     *Connection
	exchange string
}

// NewPublisher creates a new event publisher
func NewPublisher(conn *Connection, exchange string) *Publisher {
	return &Publisher{
		conn:     conn,
		exchange: exchange,
	}
}

// Publish serializes and sends a message to a specific routing key
func (p *Publisher) Publish(ctx context.Context, routingKey string, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	return p.conn.Channel.PublishWithContext(
		ctx,
		p.exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

// HandlerFunc defines the signature for message processing functions
type HandlerFunc func(ctx context.Context, body []byte) error

// Consumer handles subscribing to and processing events
type Consumer struct {
	conn   *Connection
	logger *slog.Logger
}

// NewConsumer creates a new event consumer
func NewConsumer(conn *Connection, logger *slog.Logger) *Consumer {
	return &Consumer{
		conn:   conn,
		logger: logger,
	}
}

// Subscribe binds a queue to a routing key and starts processing messages
func (c *Consumer) Subscribe(ctx context.Context, queueName, routingKey, exchange string, handler HandlerFunc) error {
	q, err := c.conn.Channel.QueueDeclare(
		queueName,
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue %s: %w", queueName, err)
	}

	err = c.conn.Channel.QueueBind(
		q.Name,
		routingKey,
		exchange,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to bind queue %s to %s: %w", queueName, routingKey, err)
	}

	msgs, err := c.conn.Channel.Consume(
		q.Name,
		"",    // consumer tag
		false, // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		return fmt.Errorf("failed to consume from %s: %w", q.Name, err)
	}

	go func() {
		for d := range msgs {
			if err := handler(ctx, d.Body); err != nil {
				c.logger.Error("message processing failed",
					"err", err,
					"routing_key", routingKey,
					"queue", queueName,
				)
				_ = d.Nack(false, true) // requeue if failed
			} else {
				_ = d.Ack(false)
			}
		}
	}()

	return nil
}
