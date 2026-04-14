package main

import (
	"sync"
	"time"
)

type RateLimiter struct {
	token       int
	maxCapacity int
	refillRate  int
	mu          sync.Mutex
}

func NewRateLimiter(capacity, refillRate int) *RateLimiter {
	rate := &RateLimiter{
		maxCapacity: capacity,
		refillRate:  refillRate,
		token:       capacity,
	}
	ticker := time.NewTicker(time.Second)
	go func() {
		for range ticker.C {
			rate.mu.Lock()
			rate.token = min(rate.token+rate.refillRate, rate.maxCapacity)
			rate.mu.Unlock()
		}
	}()
	return rate
}

func (r *RateLimiter) Allow() bool {
	r.mu.Lock()
	if r.token > 0 {
		r.token--
		r.mu.Unlock()
		return true
	}
	r.mu.Unlock()
	return false
}
