package buffer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStreamsBroker struct {
	client   redis.UniversalClient
	stream   string
	group    string
	consumer string
}

func NewRedisStreamsBroker(addr, username, password string, db int, stream, group, consumer string) (*RedisStreamsBroker, error) {
	client := redis.NewClient(&redis.Options{Addr: addr, Username: username, Password: password, DB: db})
	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}
	if stream == "" {
		return nil, errors.New("redis stream name is required")
	}
	if group == "" {
		group = "talabat-consumers"
	}
	if consumer == "" {
		consumer = fmt.Sprintf("consumer-%d", time.Now().UnixNano())
	}
	_ = client.XGroupCreateMkStream(context.Background(), stream, group, "0").Err()
	return &RedisStreamsBroker{client: client, stream: stream, group: group, consumer: consumer}, nil
}

func (b *RedisStreamsBroker) Publish(ctx context.Context, envelope *Envelope) error {
	raw, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return b.client.XAdd(ctx, &redis.XAddArgs{
		Stream: b.stream,
		Values: map[string]any{"event": raw},
	}).Err()
}

func (b *RedisStreamsBroker) Subscribe(ctx context.Context, handler Handler) error {
	for {
		messages, err := b.client.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    b.group,
			Consumer: b.consumer,
			Streams:  []string{b.stream, ">"},
			Count:    10,
			Block:    time.Second,
		}).Result()
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			if errors.Is(err, redis.Nil) {
				continue
			}
			return err
		}
		for _, stream := range messages {
			for _, message := range stream.Messages {
				raw, ok := message.Values["event"].(string)
				if !ok {
					_ = b.client.XAck(ctx, b.stream, b.group, message.ID).Err()
					continue
				}
				var envelope Envelope
				if err := json.Unmarshal([]byte(raw), &envelope); err != nil {
					_ = b.client.XAck(ctx, b.stream, b.group, message.ID).Err()
					continue
				}
				if err := handler(ctx, &envelope); err != nil {
					return err
				}
				if err := b.client.XAck(ctx, b.stream, b.group, message.ID).Err(); err != nil {
					return err
				}
			}
		}
	}
}

func (b *RedisStreamsBroker) Acknowledge(ctx context.Context, envelope *Envelope) error {
	_ = envelope
	return nil
}

func (b *RedisStreamsBroker) Close() error {
	return b.client.Close()
}
