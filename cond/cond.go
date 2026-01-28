//go:build !solution

package cond

// A Locker represents an object that can be locked and unlocked.
type Locker interface {
	Lock()
	Unlock()
}

// Cond implements a condition variable, a rendezvous point
// for goroutines waiting for or announcing the occurrence
// of an event.
//
// Each Cond has an associated Locker L (often a *sync.Mutex or *sync.RWMutex),
// which must be held when changing the condition and
// when calling the Wait method.
type Cond struct {
	L     Locker
	which chan chan struct{}
}

// New returns a new Cond with Locker l.
func New(lock Locker) *Cond {
	return &Cond{
		L:     lock,
		which: make(chan chan struct{}, 200),
	}
}

// Wait atomically unlocks c.L and suspends execution
// of the calling goroutine. After later resuming execution,
// Wait locks c.L before returning. Unlike in other systems,
// Wait cannot return unless awoken by Broadcast or Signal.
//
// Because c.L is not locked when Wait first resumes, the caller
// typically cannot assume that the condition is true when
// Wait returns. Instead, the caller should Wait in a loop:
//
//	c.L.Lock()
//	for !condition() {
//	    c.Wait()
//	}
//	... make use of condition ...
//	c.L.Unlock()
func (cond *Cond) Wait() {
	defer cond.L.Lock()

	waitChannel := cond.createWaitChannel()
	cond.enqueue(waitChannel)
	cond.L.Unlock()

	cond.waitForSignal(waitChannel)
}

func (cond *Cond) createWaitChannel() chan struct{} {
	return make(chan struct{}, 1)
}

func (cond *Cond) enqueue(waitChannel chan struct{}) {
	cond.which <- waitChannel
}

func (cond *Cond) waitForSignal(waitChannel chan struct{}) {
	<-waitChannel
}

// Signal wakes one goroutine waiting on c, if there is any.
//
// It is allowed but not required for the caller to hold c.L
// during the call.
func (cond *Cond) Signal() {
	cond.signalOne()
}

func (cond *Cond) signalOne() bool {
	select {
	case waitChannel := <-cond.which:
		cond.notify(waitChannel)
		return true
	default:
		return false
	}
}

func (cond *Cond) notify(waitChannel chan struct{}) {
	select {
	case waitChannel <- struct{}{}:
	default:
		return
	}
}

// Broadcast wakes all goroutines waiting on c.
//
// It is allowed but not required for the caller to hold c.L
// during the call.
func (cond *Cond) Broadcast() {
	cond.signalAll()
}

func (cond *Cond) signalAll() {
	for {
		if !cond.signalOne() {
			return
		}
	}
}
