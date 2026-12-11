package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

/************************************************
*
*			INSTRUMENTS
*
 ***********************************************/
// hur många totala requests har vi haft sedan start?
var httpRequestsTotal = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total number of HTTP requests.",
	},
)

// hur många pågående requests har vi?
var httpRequestsInFlight = prometheus.NewGauge(
	prometheus.GaugeOpts{
		Name: "http_requests_in_flight",
		Help: "Current number of active HTTP requests.",
	},
)

// hur lång tid tar våra requests
var httpRequestDuration = prometheus.NewHistogram(
	prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request duration in seconds.",
		Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0},
	},
)

/************************************************
*
*			MAIN
*
 ***********************************************/

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /handlingar", collect(getHandlingar))

	// prom thingys
	prometheus.MustRegister(
		httpRequestsTotal,
		httpRequestsInFlight,
		httpRequestDuration,
	)
	mux.Handle("GET /metrics", promhttp.Handler())

	log.Fatal(http.ListenAndServe(":8000", mux))
}

/************************************************
*
*			HELPERS
*
 ***********************************************/
func getHandlingar(w http.ResponseWriter, r *http.Request) {

	// behöver ändra här
	httpRequestsTotal.Inc()

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `[]`)
}

func collect(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			httpRequestsTotal.Inc()

			// räkna upp innan funktionen - räkna ifrån efter den körts
			httpRequestsInFlight.Inc()
			defer httpRequestsInFlight.Dec()

			next.ServeHTTP(w, r)

			duration := time.Since(start).Seconds()
			httpRequestDuration.Observe(duration)

		},
	)
}
