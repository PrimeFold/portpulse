package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := envOr("PORTPULSE_PORT", "8080")
	upstream := envOr("PORTPULSE_UPSTREAM_URL", "http://127.0.0.1:8000")
	traceAddr := envOr("PORTPULSE_TRACEPULSE_ADDR", "127.0.0.1:50051")
	bytecacheAddr := os.Getenv("PORTPULSE_BYTECACHE_ADDR")

	rps := 100
	if raw := os.Getenv("PORTPULSE_RATE_LIMIT_RPS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			rps = parsed
		}
	}

	tracer, err := NewTracer(traceAddr)
	if err != nil {
		log.Fatalf("failed to init tracer: %v", err)
	}
	defer tracer.Close()

	var rateLimitMiddleware func(http.Handler) http.Handler
	if bytecacheAddr != "" {
		rateLimitMiddleware = NewRateLimiter(bytecacheAddr, rps, 1).Middleware
	} else {
		rateLimitMiddleware = NewSharedRateLimiter(rps, 1).Middleware
	}

	proxyHandler, err := NewReverseProxy(upstream)
	if err != nil {
		log.Fatalf("failed to init reverse proxy: %v", err)
	}

	handler := tracer.Middleware(rateLimitMiddleware(proxyHandler))

	log.Printf("PortPulse API Gateway listening on :%s (upstream=%s, rps=%d)", port, upstream, rps)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
