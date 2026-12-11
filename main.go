package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

var httpRequestsTotal atomic.Uint64

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /handlingar", getHandlingar)
	mux.HandleFunc("GET /metrics", getMetrics)

	log.Fatal(http.ListenAndServe(":8000", mux))
}

func getHandlingar(w http.ResponseWriter, r *http.Request) {

	httpRequestsTotal.Add(1)

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `[]`)
}

func getMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(
		"Content-Type",
		"text/plain; version=0.0.4",
	)

	fmt.Fprintln(w, "# TYPE http_requests_total counter")

	fmt.Fprintf(w, "http_requests_total %d\n",
		httpRequestsTotal.Load(),
	)
}
