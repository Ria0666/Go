//go:build !solution

package batcher

import (
	"sync"
	"time"

	"gitlab.com/slon/shad-go/batcher/slow"
)

type call struct {
	gate chan struct{}
	done chan struct{}
	val  interface{}
}

type Batcher struct {
	src *slow.Value

	mu  sync.Mutex
	cur *call
}

const coalesceWindow = 150 * time.Microsecond

func NewBatcher(v *slow.Value) *Batcher {
	return &Batcher{src: v}
}

func (b *Batcher) Load() interface{} {
	for {
		b.mu.Lock()
		c := b.cur
		if c == nil {
			c = &call{gate: make(chan struct{}), done: make(chan struct{})}
			b.cur = c
			b.mu.Unlock()

			time.Sleep(coalesceWindow)

			close(c.gate)

			val := b.src.Load()

			c.val = val
			close(c.done)

			b.mu.Lock()
			if b.cur == c {
				b.cur = nil
			}
			b.mu.Unlock()

			return val
		}
		b.mu.Unlock()
		select {
		case <-c.gate:
			<-c.done
			continue
		default:
			<-c.done
			return c.val
		}
	}
}
