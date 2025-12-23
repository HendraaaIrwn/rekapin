package queue

import (
	"context"
	"sync"
	"time"
)

type MemoryQueue struct {
	mu     sync.Mutex
	buffer chan Job
}

func NewMemoryQueue(size int) *MemoryQueue {
	if size <= 0 {
		size = 100
	}
	return &MemoryQueue{buffer: make(chan Job, size)}
}

func (q *MemoryQueue) Enqueue(ctx context.Context, job Job) error {
	q.mu.Lock()
	if job.ID == "" {
		job.ID = "job_" + time.Now().UTC().Format("20060102150405.000000000")
	}
	if job.CreatedAt.IsZero() {
		job.CreatedAt = time.Now().UTC()
	}
	q.mu.Unlock()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case q.buffer <- job:
		return nil
	}
}

func (q *MemoryQueue) Subscribe(ctx context.Context, handler func(context.Context, Job) error) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case job := <-q.buffer:
			if err := handler(ctx, job); err != nil {
				return err
			}
		}
	}
}
