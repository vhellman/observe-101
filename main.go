package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// använd helpers istället
var httpRequestsTotal = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total number of HTTP requests.",
	},
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /handlingar", getHandlingar)

	// prom thingys
	prometheus.MustRegister(httpRequestsTotal)
	mux.Handle("GET /metrics", promhttp.Handler())

	log.Fatal(http.ListenAndServe(":8000", mux))
}

func getHandlingar(w http.ResponseWriter, r *http.Request) {

	// behöver ändra här
	httpRequestsTotal.Inc()

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `[]`)
}
