package buffer

import (
	"context"
	"testing"
)

func TestMemoryBrokerPublish(t *testing.T) {
	broker := NewMemoryBroker()
	envelope, err := NewEnvelope(EventUserCreated, "auth", UserCreatedPayload{
		UserID: "user-1",
		Email:  "user@example.com",
		Role:   "customer",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := broker.Publish(context.Background(), envelope); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := broker.Subscribe(ctx, func(context.Context, *Envelope) error { return nil }); err == nil {
		t.Fatal("expected canceled context error")
	}
}
