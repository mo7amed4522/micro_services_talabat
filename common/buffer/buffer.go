package buffer

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrBrokerClosed = errors.New("buffer broker is closed")
var ErrNotSupported = errors.New("buffer operation is not supported")

type Envelope struct {
	ID      string          `json:"id"`
	Type    EventType       `json:"type"`
	Source  string          `json:"source"`
	Time    time.Time       `json:"time"`
	TraceID string          `json:"trace_id,omitempty"`
	Payload json.RawMessage `json:"payload"`
}

func NewEnvelope(eventType EventType, source string, payload any) (*Envelope, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &Envelope{
		ID:      uuid.NewString(),
		Type:    eventType,
		Source:  source,
		Time:    time.Now().UTC(),
		Payload: raw,
	}, nil
}

type Handler func(context.Context, *Envelope) error

type Broker interface {
	Publish(context.Context, *Envelope) error
	Subscribe(context.Context, Handler) error
	Acknowledge(context.Context, *Envelope) error
	Close() error
}

type FactoryConfig struct {
	Driver         string
	RedisAddr      string
	RedisUsername  string
	RedisPassword  string
	RedisDB        int
	Stream         string
	ConsumerGroup  string
	ConsumerName   string
	KafkaBrokers   []string
	KafkaTopic     string
	KafkaGroup     string
	RabbitURL      string
	RabbitExchange string
	RabbitQueue    string
}
