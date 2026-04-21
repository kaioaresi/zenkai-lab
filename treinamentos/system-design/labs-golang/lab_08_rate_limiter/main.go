package main

import (
	"fmt"
	"time"
)

type tokenBucket struct {
	capacity   float64
	tokens     float64
	refillRate float64
	lastRefill time.Time
}

func newTokenBucket(capacity int, refillPerSecond float64) *tokenBucket {
	return &tokenBucket{
		capacity:   float64(capacity),
		tokens:     float64(capacity),
		refillRate: refillPerSecond,
		lastRefill: time.Now(),
	}
}

func (b *tokenBucket) allow() bool {
	now := time.Now()
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens += elapsed * b.refillRate
	if b.tokens > b.capacity {
		b.tokens = b.capacity
	}
	b.lastRefill = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

type slidingWindowCounter struct {
	limit       int
	window      time.Duration
	currentFrom time.Time
	current     int
	previous    int
}

func newSlidingWindowCounter(limit int, window time.Duration) *slidingWindowCounter {
	return &slidingWindowCounter{limit: limit, window: window, currentFrom: time.Now()}
}

func (s *slidingWindowCounter) allow() bool {
	now := time.Now()
	for now.Sub(s.currentFrom) >= s.window {
		s.previous = s.current
		s.current = 0
		s.currentFrom = s.currentFrom.Add(s.window)
	}

	elapsedRatio := now.Sub(s.currentFrom).Seconds() / s.window.Seconds()
	weighted := float64(s.previous)*(1-elapsedRatio) + float64(s.current)
	if weighted >= float64(s.limit) {
		return false
	}
	s.current++
	return true
}

func main() {
	fmt.Println("=== Lab 08: Rate Limiting ===")
	fmt.Println("Token bucket permite bursts curtos, mas limita o consumo sustentado.")
	bucket := newTokenBucket(5, 2)
	for i := 1; i <= 12; i++ {
		status := "200 OK"
		if !bucket.allow() {
			status = "429 Too Many Requests"
		}
		fmt.Printf("token-bucket request=%02d status=%s tokens=%.1f\n", i, status, bucket.tokens)
		time.Sleep(150 * time.Millisecond)
	}

	fmt.Println("\nSliding window suaviza a fronteira entre janelas fixas.")
	window := newSlidingWindowCounter(5, time.Second)
	for i := 1; i <= 12; i++ {
		status := "200 OK"
		if !window.allow() {
			status = "429 Too Many Requests"
		}
		fmt.Printf("sliding-window request=%02d status=%s current=%d previous=%d\n", i, status, window.current, window.previous)
		time.Sleep(150 * time.Millisecond)
	}
}
