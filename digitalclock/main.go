//go:build !solution

package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := flag.Int("port", 8080, "HTTP server port")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/", clockHandler)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("digitalclock listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
