package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestProbeExchange_BasicStats(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()

	ep := ExchangeEndpoint{Exchange: "test", Name: "GET /ok", URL: srv.URL}
	result := ProbeExchange(context.Background(), ep, 10, 5*time.Second)

	if result.Samples != 10 {
		t.Fatalf("expected 10 samples, got %d", result.Samples)
	}
	if result.Iterations != 10 {
		t.Fatalf("expected 10 iterations, got %d", result.Iterations)
	}
	if result.AvgMs <= 0 {
		t.Fatal("avg should be > 0")
	}
	if result.P50Ms <= 0 {
		t.Fatal("p50 should be > 0")
	}
	if result.P50Ms > result.P95Ms {
		t.Fatal("p50 should be <= p95")
	}
	if result.P95Ms > result.P99Ms {
		t.Fatal("p95 should be <= p99")
	}
}

func TestProbeExchange_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(200)
	}))
	defer srv.Close()

	ep := ExchangeEndpoint{Exchange: "slow", Name: "GET /slow", URL: srv.URL}
	result := ProbeExchange(context.Background(), ep, 3, 50*time.Millisecond)

	if result.Samples != 0 {
		t.Fatalf("expected 0 samples (all timed out), got %d", result.Samples)
	}
	if result.AvgMs != 0 {
		t.Fatal("avg should be 0 for no samples")
	}
}

func TestProbeExchange_PartialFailure(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := count.Add(1)
		if n%3 == 0 { // fail every 3rd request (including warmup)
			w.WriteHeader(500)
			return
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()

	ep := ExchangeEndpoint{Exchange: "flaky", Name: "GET /flaky", URL: srv.URL}
	result := ProbeExchange(context.Background(), ep, 10, 5*time.Second)

	// warmup is request 1 (ok), then 10 iterations: requests 2-11
	// fails at 3, 6, 9 → 3 failures out of 10 → 7 successes
	if result.Samples != 7 {
		t.Fatalf("expected 7 samples, got %d", result.Samples)
	}
}

func TestPercentiles_KnownValues(t *testing.T) {
	durations := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		30 * time.Millisecond,
		40 * time.Millisecond,
		50 * time.Millisecond,
	}

	avg, p50, p95, p99 := percentiles(durations)

	if avg != 30.0 {
		t.Fatalf("expected avg=30.0, got %.1f", avg)
	}
	if p50 != 30.0 {
		t.Fatalf("expected p50=30.0, got %.1f", p50)
	}
	if p95 != 50.0 {
		t.Fatalf("expected p95=50.0, got %.1f", p95)
	}
	if p99 != 50.0 {
		t.Fatalf("expected p99=50.0, got %.1f", p99)
	}
}

func TestPercentiles_Empty(t *testing.T) {
	avg, p50, p95, p99 := percentiles(nil)
	if avg != 0 || p50 != 0 || p95 != 0 || p99 != 0 {
		t.Fatal("empty slice should return all zeros")
	}
}

func TestPercentiles_Single(t *testing.T) {
	avg, p50, p95, p99 := percentiles([]time.Duration{42 * time.Millisecond})
	if avg != 42.0 || p50 != 42.0 || p95 != 42.0 || p99 != 42.0 {
		t.Fatalf("single element should return same value for all, got avg=%.1f p50=%.1f p95=%.1f p99=%.1f", avg, p50, p95, p99)
	}
}
