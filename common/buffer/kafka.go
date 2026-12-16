package buffer

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/IBM/sarama"
)

type KafkaBroker struct {
	brokers  []string
	topic    string
	group    string
	producer sarama.SyncProducer
	consumer sarama.ConsumerGroup
}

func NewKafkaBroker(brokers []string, topic, group string) (Broker, error) {
	if len(brokers) == 0 || topic == "" {
		return nil, errors.New("kafka brokers and topic are required")
	}
	if group == "" {
		group = "talabat-consumers"
	}
	config := sarama.NewConfig()
	config.Version = sarama.V2_8_0_0
	config.Consumer.Return.Errors = true
	config.Producer.Return.Successes = true
	config.Consumer.Offsets.Initial = sarama.OffsetNewest
	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, err
	}
	consumer, err := sarama.NewConsumerGroup(brokers, group, config)
	if err != nil {
		_ = producer.Close()
		return nil, err
	}
	return &KafkaBroker{brokers: brokers, topic: topic, group: group, producer: producer, consumer: consumer}, nil
}

func (b *KafkaBroker) Publish(ctx context.Context, envelope *Envelope) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	_, _, err = b.producer.SendMessage(&sarama.ProducerMessage{
		Topic: b.topic,
		Key:   sarama.StringEncoder(envelope.ID),
		Value: sarama.ByteEncoder(raw),
	})
	return err
}

func (b *KafkaBroker) Subscribe(ctx context.Context, handler Handler) error {
	kafkaHandler := &kafkaConsumerHandler{handler: handler}
	for {
		if err := b.consumer.Consume(ctx, []string{b.topic}, kafkaHandler); err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

func (*KafkaBroker) Acknowledge(context.Context, *Envelope) error { return nil }

func (b *KafkaBroker) Close() error {
	var first error
	if b.consumer != nil {
		first = b.consumer.Close()
	}
	if b.producer != nil {
		if err := b.producer.Close(); first == nil {
			first = err
		}
	}
	return first
}

type kafkaConsumerHandler struct {
	handler Handler
}

func (*kafkaConsumerHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (*kafkaConsumerHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h *kafkaConsumerHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for message := range claim.Messages() {
		var envelope Envelope
		if err := json.Unmarshal(message.Value, &envelope); err != nil {
			session.MarkMessage(message, "")
			continue
		}
		if err := h.handler(session.Context(), &envelope); err != nil {
			return err
		}
		session.MarkMessage(message, "")
	}
	return nil
}
