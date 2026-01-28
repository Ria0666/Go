//go:build !solution

package once

type Once struct {
	done chan struct{}
	m    chan struct{}
}

func New() *Once {
	o := &Once{
		done: make(chan struct{}),
		m:    make(chan struct{}, 1),
	}
	o.m <- struct{}{}
	return o
}

func (o *Once) Do(f func()) {
	select {
	case <-o.done:
		return
	default:
	}

	<-o.m
	defer func() { o.m <- struct{}{} }()

	select {
	case <-o.done:
		return
	default:
		defer close(o.done)
		f()
	}
}
