//go:build !solution

// Package rwmutex provides a reader-writer mutex implementation.
package rwmutex

// RWMutex represents a reader-writer mutex.
// It allows multiple readers or one writer at a time.
type RWMutex struct {
	readers   int
	readChan  chan int
	writeChan chan struct{}
	mutexChan chan struct{}
}

// New creates and returns a new RWMutex instance.
func New() *RWMutex {
	rw := &RWMutex{
		readChan:  make(chan int, 1),
		writeChan: make(chan struct{}, 1),
		mutexChan: make(chan struct{}, 1),
	}
	rw.readChan <- 0
	rw.writeChan <- struct{}{}
	rw.mutexChan <- struct{}{}
	return rw
}

// RLock acquires a read lock.
// Multiple readers can acquire the lock simultaneously.
func (rw *RWMutex) RLock() {
	rw.acquireReadLock()
}

// RUnlock releases a read lock.
func (rw *RWMutex) RUnlock() {
	rw.releaseReadLock()
}

// Lock acquires a write lock.
// Only one writer can acquire the lock at a time.
func (rw *RWMutex) Lock() {
	rw.acquireWriteLock()
}

// Unlock releases a write lock.
func (rw *RWMutex) Unlock() {
	rw.releaseWriteLock()
}

func (rw *RWMutex) acquireReadLock() {
	<-rw.mutexChan
	rw.readers = <-rw.readChan

	if rw.readers == 0 {
		<-rw.writeChan
	}

	rw.readers++
	rw.readChan <- rw.readers
	rw.mutexChan <- struct{}{}
}

func (rw *RWMutex) releaseReadLock() {
	<-rw.mutexChan
	rw.readers = <-rw.readChan

	if rw.readers == 1 {
		rw.writeChan <- struct{}{}
	}

	rw.readers--
	rw.readChan <- rw.readers
	rw.mutexChan <- struct{}{}
}

func (rw *RWMutex) acquireWriteLock() {
	<-rw.writeChan
}

func (rw *RWMutex) releaseWriteLock() {
	rw.writeChan <- struct{}{}
}
