package main

import (
	"sync"
	"time"
)

// RateLimiter implements a sliding-window rate limiter
type RateLimiter struct {
	mu               sync.Mutex
	requests         []time.Time
	requestsPerMinute int
}

// NewRateLimiter creates a new rate limiter with the specified requests per minute
func NewRateLimiter(requestsPerMinute int) *RateLimiter {
	return &RateLimiter{
		requestsPerMinute: requestsPerMinute,
		requests:          make([]time.Time, 0),
	}
}

// Acquire blocks until a request can be made
func (rl *RateLimiter) Acquire() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	// Remove requests older than 1 minute
	cutoff := now.Add(-time.Minute)
	newRequests := make([]time.Time, 0, len(rl.requests))
	for _, req := range rl.requests {
		if req.After(cutoff) {
			newRequests = append(newRequests, req)
		}
	}
	rl.requests = newRequests

	// If at capacity, wait until the oldest request expires
	if len(rl.requests) >= rl.requestsPerMinute {
		waitDuration := time.Until(rl.requests[0].Add(time.Minute))
		if waitDuration > 0 {
			time.Sleep(waitDuration)
		}
		// After waiting, remove the old request
		if len(rl.requests) > 0 {
			rl.requests = rl.requests[1:]
		}
	}

	// Record this request
	rl.requests = append(rl.requests, time.Now())
}
