//go:build !solution

package dupcall

import (
	"context"
	"sync"
)

type run struct {
	done chan struct{}
	res  interface{}
	err  error
}

type Call struct {
	mu   sync.Mutex
	curr *run
}

func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func (c *Call) ensureRun(ctx context.Context, cb func(context.Context) (interface{}, error)) *run {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.curr == nil || isClosed(c.curr.done) {
		r := &run{done: make(chan struct{})}
		c.curr = r

		go func(rn *run) {
			res, err := cb(ctx)
			rn.res, rn.err = res, err
			close(rn.done)
		}(r)
	}
	return c.curr
}

func (c *Call) Do(ctx context.Context, cb func(context.Context) (interface{}, error)) (interface{}, error) {
	r := c.ensureRun(ctx, cb)

	select {
	case <-r.done:
		return r.res, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
