package buffer

import (
	"context"
	"sync"
)

type MemoryBroker struct {
	mu     sync.RWMutex
	events []*Envelope
	closed bool
}

func NewMemoryBroker() *MemoryBroker {
	return &MemoryBroker{}
}

func (b *MemoryBroker) Publish(_ context.Context, envelope *Envelope) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return ErrBrokerClosed
	}
	copyEnvelope := *envelope
	copyEnvelope.Payload = append([]byte(nil), envelope.Payload...)
	b.events = append(b.events, &copyEnvelope)
	return nil
}

func (b *MemoryBroker) Subscribe(ctx context.Context, handler Handler) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		b.mu.Lock()
		if len(b.events) == 0 {
			b.mu.Unlock()
			continue
		}
		envelope := b.events[0]
		b.events = b.events[1:]
		b.mu.Unlock()
		if err := handler(ctx, envelope); err != nil {
			return err
		}
	}
}

func (b *MemoryBroker) Acknowledge(context.Context, *Envelope) error {
	return nil
}

func (b *MemoryBroker) Close() error {
	b.mu.Lock()
	b.closed = true
	b.mu.Unlock()
	return nil
}
