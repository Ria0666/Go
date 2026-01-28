//go:build !solution

package tparallel

type T struct {
	finished   chan struct{}
	bar        chan struct{}
	parent     *T
	subtest    []*T
	isParallel bool
}

func NewT(t *T) *T {
	return &T{
		finished: make(chan struct{}),
		bar:      make(chan struct{}),
		parent:   t,
		subtest:  nil,
	}
}

func TMake() *T {
	return NewT(nil)
}

func (t *T) Parallel() {
	t.isParallel = true
	t.parent.subtest = append(t.parent.subtest, t)
	t.finished <- struct{}{}
	<-t.parent.bar
}

func (t *T) tRunner(subtest func(t *T)) {
	subtest(t)

	close(t.bar)

	for _, ch := range t.subtest {
		<-ch.finished
	}

	if t.isParallel {
		t.parent.finished <- struct{}{}
	}

	t.finished <- struct{}{}
}

func (t *T) Run(subtest func(t *T)) {
	child := NewT(t)
	go child.tRunner(subtest)
	<-child.finished
}

func Run(topTests []func(t *T)) {
	root := TMake()

	for _, fn := range topTests {
		root.Run(fn)
	}

	close(root.bar)

	for range root.subtest {
		<-root.finished
	}
}
