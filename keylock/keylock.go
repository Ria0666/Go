//go:build !solution

package keylock

import (
	"sort"
	"sync"
)

type token struct{}
type sem = chan token

type KeyLock struct {
	mu   sync.Mutex
	pool map[string]sem
}

func New() *KeyLock {
	return &KeyLock{pool: make(map[string]sem)}
}

func normalize(keys []string) []string {
	if len(keys) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		set[k] = struct{}{}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (kl *KeyLock) getSem(k string) sem {
	kl.mu.Lock()
	defer kl.mu.Unlock()

	if s, ok := kl.pool[k]; ok {
		return s
	}
	s := make(sem, 1)
	s <- token{}
	kl.pool[k] = s
	return s
}

func takeOrCancel(s sem, cancel <-chan struct{}) bool {
	select {
	case <-cancel:
		return false
	case <-s:
		return true
	}
}

func (kl *KeyLock) giveBack(k string) {
	kl.mu.Lock()
	s := kl.pool[k]
	kl.mu.Unlock()

	if s == nil {
		return
	}
	select {
	case s <- token{}:
	default:
	}
}

func (kl *KeyLock) lockMany(keys []string, cancel <-chan struct{}) (canceled bool, acquired []string) {
	acquired = make([]string, 0, len(keys))
	for _, k := range keys {
		if ok := takeOrCancel(kl.getSem(k), cancel); !ok {
			for i := len(acquired) - 1; i >= 0; i-- {
				kl.giveBack(acquired[i])
			}
			return true, nil
		}
		acquired = append(acquired, k)
	}
	return false, acquired
}

func (kl *KeyLock) LockKeys(keys []string, cancel <-chan struct{}) (bool, func()) {
	keys = normalize(keys)

	canceled, acquired := kl.lockMany(keys, cancel)
	if canceled {
		return true, func() {}
	}
	return false, func() {
		for _, k := range acquired {
			kl.giveBack(k)
		}
	}
}
