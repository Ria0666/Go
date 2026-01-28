//go:build !solution

package consistenthash

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"sync"
)

type Node interface {
	ID() string
}

type ConsistentHash[N Node] struct {
	replicas int
	ring     []int
	owner    map[int]*N
	mu       sync.RWMutex
}

func New[N Node]() *ConsistentHash[N] {
	return &ConsistentHash[N]{
		replicas: 92,
		ring:     []int{},
		owner:    make(map[int]*N),
	}
}

func (h *ConsistentHash[N]) AddNode(n *N) {
	h.mu.Lock()
	for i := 0; i < h.replicas; i++ {
		v := fmt.Sprintf("%s#%d", (*n).ID(), i)
		hv := makeHash(v)
		h.insert(hv, n)
	}
	h.mu.Unlock()
}

func (h *ConsistentHash[N]) GetNode(k string) *N {
	h.mu.RLock()
	if len(h.ring) == 0 {
		h.mu.RUnlock()
		return nil
	}

	hv := makeHash(k)
	i := search(h.ring, hv)
	res := h.owner[h.ring[i]]

	h.mu.RUnlock()
	return res
}

func (h *ConsistentHash[N]) RemoveNode(n *N) {
	h.mu.Lock()
	for i := 0; i < h.replicas; i++ {
		v := fmt.Sprintf("%s#%d", (*n).ID(), i)
		hv := makeHash(v)
		h.remove(hv)
	}
	h.mu.Unlock()
}

func makeHash(s string) int {
	h := sha256.Sum256([]byte(s))
	return int(h[0])<<24 | int(h[1])<<16 | int(h[2])<<8 | int(h[3])
}

func search(r []int, x int) int {
	i := sort.Search(len(r), func(j int) bool { return r[j] >= x })
	if i == len(r) {
		return 0
	}
	return i
}

func (h *ConsistentHash[N]) insert(x int, n *N) {
	pos := sort.Search(len(h.ring), func(i int) bool { return h.ring[i] >= x })
	h.ring = append(h.ring, 0)
	copy(h.ring[pos+1:], h.ring[pos:])
	h.ring[pos] = x
	h.owner[x] = n
}

func (h *ConsistentHash[N]) remove(x int) {
	pos := sort.Search(len(h.ring), func(i int) bool { return h.ring[i] >= x })
	if pos < len(h.ring) && h.ring[pos] == x {
		copy(h.ring[pos:], h.ring[pos+1:])
		h.ring = h.ring[:len(h.ring)-1]
		delete(h.owner, x)
	}
}
