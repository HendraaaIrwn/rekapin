package queue

import (
	"context"
	"errors"
	"time"
)

type Job struct {
	ID        string
	Type      string
	Payload   []byte
	CreatedAt time.Time
}

type Queue interface {
	Enqueue(ctx context.Context, job Job) error
	Subscribe(ctx context.Context, handler func(context.Context, Job) error) error
}

var ErrQueueNotConfigured = errors.New("queue not configured")

type NopQueue struct{}

func (n NopQueue) Enqueue(ctx context.Context, job Job) error {
	return ErrQueueNotConfigured
}

func (n NopQueue) Subscribe(ctx context.Context, handler func(context.Context, Job) error) error {
	return ErrQueueNotConfigured
}
