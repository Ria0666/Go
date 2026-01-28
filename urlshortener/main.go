//go:build !solution

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"strings"
	"sync"
)

type store struct {
	mu   sync.RWMutex
	data map[string]string
}

func newStore() *store {
	return &store{data: make(map[string]string)}
}

func (s *store) put(key, url string) {
	s.mu.Lock()
	s.data[key] = url
	s.mu.Unlock()
}

func (s *store) get(key string) (string, bool) {
	s.mu.RLock()
	url, ok := s.data[key]
	s.mu.RUnlock()
	return url, ok
}

type service struct {
	st *store
}

func (svc *service) keyFor(url string) string {
	sum := sha256.Sum256([]byte(url))
	return hex.EncodeToString(sum[:])[:10]
}

func (svc *service) shorten(url string) string {
	k := svc.keyFor(url)
	svc.st.put(k, url)
	return k
}

type app struct {
	svc *service
}

type shortenReq struct {
	URL string `json:"url"`
}
type shortenResp struct {
	URL string `json:"url"`
	Key string `json:"key"`
}

func (a *app) handleShorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	defer func() {
		if err := r.Body.Close(); err != nil {
			log.Printf("close request body: %v", err)
		}
	}()

	var in shortenReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil || strings.TrimSpace(in.URL) == "" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	key := a.svc.shorten(in.URL)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(shortenResp{URL: in.URL, Key: key}); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func (a *app) handleGo(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/go/")
	if key == "" {
		http.Error(w, "key not found", http.StatusNotFound)
		return
	}
	url, ok := a.svc.st.get(key)
	if !ok {
		http.Error(w, "key not found", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, url, http.StatusFound)
}

func main() {
	port := flag.String("port", "8080", "HTTP server port")
	flag.Parse()

	st := newStore()
	svc := &service{st: st}
	ap := &app{svc: svc}

	mux := http.NewServeMux()
	mux.HandleFunc("/shorten", ap.handleShorten)
	mux.HandleFunc("/go/", ap.handleGo)

	addr := ":" + *port
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
