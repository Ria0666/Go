//go:build !solution

package ratelimit

import (
	"context"
	"errors"
	"time"
)

var ErrStopped = errors.New("limiter stopped")

// Limiter is precise rate limiter with context support.
type Limiter struct {
	semaphore chan struct{}
	events    []time.Time
	duration  time.Duration
	capacity  int
	terminate chan struct{}
	lock      chan struct{}
}

func (l *Limiter) Acquire(ctx context.Context) error {
	select {
	case <-l.terminate:
		return ErrStopped
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	<-l.lock
	defer func() { l.lock <- struct{}{} }()

	currentTime := time.Now()

	if len(l.events) < l.capacity {
		l.events = append(l.events, currentTime)
		return nil
	}

	oldest := l.events[0]
	for oldest.Add(l.duration).After(currentTime) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-l.terminate:
			return ErrStopped
		default:
			currentTime = time.Now()
		}
	}

	l.events = l.events[1:]
	l.events = append(l.events, currentTime)
	return nil
}

// NewLimiter returns limiter that throttles rate of successful Acquire() calls
// to maxSize events at any given interval.
func NewLimiter(maxCount int, interval time.Duration) *Limiter {
	rc := &Limiter{
		semaphore: make(chan struct{}, 1),
		events:    make([]time.Time, 0, maxCount),
		duration:  interval,
		capacity:  maxCount,
		terminate: make(chan struct{}),
		lock:      make(chan struct{}, 1),
	}
	rc.lock <- struct{}{}
	return rc
}

func (l *Limiter) Stop() {
	close(l.terminate)
}
