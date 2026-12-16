package buffer

import (
	"context"
	"encoding/json"
	"errors"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQBroker struct {
	connection *amqp.Connection
	channel    *amqp.Channel
	exchange   string
	queue      string
}

func NewRabbitMQBroker(url, exchange, queue string) (Broker, error) {
	if url == "" || queue == "" {
		return nil, errors.New("rabbitmq url and queue are required")
	}
	if exchange == "" {
		exchange = "talabat.events"
	}
	connection, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	channel, err := connection.Channel()
	if err != nil {
		_ = connection.Close()
		return nil, err
	}
	if err := channel.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		_ = channel.Close()
		_ = connection.Close()
		return nil, err
	}
	if _, err := channel.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		_ = channel.Close()
		_ = connection.Close()
		return nil, err
	}
	if err := channel.QueueBind(queue, "#", exchange, false, nil); err != nil {
		_ = channel.Close()
		_ = connection.Close()
		return nil, err
	}
	return &RabbitMQBroker{connection: connection, channel: channel, exchange: exchange, queue: queue}, nil
}

func (b *RabbitMQBroker) Publish(ctx context.Context, envelope *Envelope) error {
	raw, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return b.channel.PublishWithContext(ctx, b.exchange, string(envelope.Type), false, false, amqp.Publishing{
		ContentType:  "application/json",
		MessageId:    envelope.ID,
		Body:         raw,
		DeliveryMode: amqp.Persistent,
	})
}

func (b *RabbitMQBroker) Subscribe(ctx context.Context, handler Handler) error {
	deliveries, err := b.channel.Consume(b.queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case delivery := <-deliveries:
			var envelope Envelope
			if err := json.Unmarshal(delivery.Body, &envelope); err != nil {
				_ = delivery.Nack(false, false)
				continue
			}
			if err := handler(ctx, &envelope); err != nil {
				_ = delivery.Nack(false, true)
				continue
			}
			if err := delivery.Ack(false); err != nil {
				return err
			}
		}
	}
}

func (*RabbitMQBroker) Acknowledge(context.Context, *Envelope) error { return nil }

func (b *RabbitMQBroker) Close() error {
	if b.channel != nil {
		_ = b.channel.Close()
	}
	if b.connection != nil {
		return b.connection.Close()
	}
	return nil
}
