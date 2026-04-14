package main

import "github.com/prometheus/client_golang/prometheus"

func init() {
	prometheus.MustRegister(totalRequests)
	prometheus.MustRegister(rateLimitedRequest)
	prometheus.MustRegister(currentQueueSize)
}

var totalRequests = prometheus.NewCounter(prometheus.CounterOpts{
	Name: "tcp_total_requests",
	Help: "Total number of TCP connections accepted",
})

var rateLimitedRequest = prometheus.NewCounter(prometheus.CounterOpts{
	Name: "tcp_rate_limited_requests",
	Help: "Total number of Rate Limited connections",
})

var currentQueueSize = prometheus.NewGauge(prometheus.GaugeOpts{
	Name: "current_queue_size",
	Help: "Currently serving connections queue size",
})
