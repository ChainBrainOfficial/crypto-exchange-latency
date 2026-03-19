package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

// ExchangeEndpoint defines a public API endpoint to probe.
type ExchangeEndpoint struct {
	Exchange string
	Name     string
	URL      string
	Method   string // "GET" (default) or "POST"
	Body     string // Optional request body for POST endpoints
}

var defaultEndpoints = []ExchangeEndpoint{
	// --- Tier 1: highest volume CEXes ---
	{"binance", "GET /api/v3/ping", "https://api.binance.com/api/v3/ping", "", ""},
	{"coinbase", "GET /v2/time", "https://api.coinbase.com/v2/time", "", ""},
	{"bybit", "GET /v5/market/time", "https://api.bybit.com/v5/market/time", "", ""},
	{"okx", "GET /api/v5/public/time", "https://www.okx.com/api/v5/public/time", "", ""},
	{"kraken", "GET /0/public/Time", "https://api.kraken.com/0/public/Time", "", ""},
	{"bitfinex", "GET /v2/platform/status", "https://api-pub.bitfinex.com/v2/platform/status", "", ""},
	{"htx", "GET /v1/common/timestamp", "https://api.huobi.pro/v1/common/timestamp", "", ""},
	{"gate", "GET /api/v4/spot/time", "https://api.gateio.ws/api/v4/spot/time", "", ""},
	{"kucoin", "GET /api/v1/timestamp", "https://api.kucoin.com/api/v1/timestamp", "", ""},
	{"mexc", "GET /api/v3/ping", "https://api.mexc.com/api/v3/ping", "", ""},
	{"crypto.com", "GET /public/get-instruments", "https://api.crypto.com/exchange/v1/public/get-instruments", "", ""},

	// --- Tier 2: major CEXes ---
	{"poloniex", "GET /timestamp", "https://api.poloniex.com/timestamp", "", ""},
	{"bitstamp", "GET /api/v2/status/", "https://www.bitstamp.net/api/v2/status/", "", ""},
	{"gemini", "GET /v1/symbols", "https://api.gemini.com/v1/symbols", "", ""},
	{"bitget", "GET /api/v2/public/time", "https://api.bitget.com/api/v2/public/time", "", ""},
	{"bingx", "GET /openApi/swap/v2/server/time", "https://open-api.bingx.com/openApi/swap/v2/server/time", "", ""},
	{"deribit", "GET /api/v2/public/get_time", "https://www.deribit.com/api/v2/public/get_time", "", ""},
	{"phemex", "GET /public/time", "https://api.phemex.com/public/time", "", ""},
	{"bitmex", "GET /api/v1", "https://www.bitmex.com/api/v1", "", ""},
	{"upbit", "GET /v1/market/all", "https://api.upbit.com/v1/market/all", "", ""},
	{"bithumb", "GET /public/ticker/BTC_KRW", "https://api.bithumb.com/public/ticker/BTC_KRW", "", ""},

	// --- Tier 3: mid-size CEXes ---
	{"whitebit", "GET /api/v4/public/time", "https://whitebit.com/api/v4/public/time", "", ""},
	{"coinex", "GET /v2/ping", "https://api.coinex.com/v2/ping", "", ""},
	{"lbank", "GET /v2/timestamp.do", "https://api.lbkex.com/v2/timestamp.do", "", ""},
	{"ascendex", "GET /api/pro/v1/ticker", "https://ascendex.com/api/pro/v1/ticker?symbol=BTC/USDT", "", ""},

	{"btse", "GET /spot/api/v3.2/time", "https://api.btse.com/spot/api/v3.2/time", "", ""},
	{"bitrue", "GET /api/v1/ping", "https://openapi.bitrue.com/api/v1/ping", "", ""},
	{"xt", "GET /v4/public/time", "https://sapi.xt.com/v4/public/time", "", ""},
	{"toobit", "GET /api/v1/ping", "https://api.toobit.com/api/v1/ping", "", ""},
	{"hashkey", "GET /api/v1/time", "https://api-pro.hashkey.com/api/v1/time", "", ""},
	{"backpack", "GET /api/v1/ping", "https://api.backpack.exchange/api/v1/ping", "", ""},

	// --- DEXes / hybrid (REST-accessible) ---
	{"dydx", "GET /v4/time", "https://indexer.dydx.trade/v4/time", "", ""},
	{"hyperliquid", "POST /info (meta)", "https://api.hyperliquid.xyz/info", "POST", `{"type":"meta"}`},
}

// ProbeResult holds latency statistics for one endpoint.
type ProbeResult struct {
	Exchange   string  `json:"exchange"`
	Endpoint   string  `json:"endpoint"`
	Samples    int     `json:"samples"`
	Iterations int     `json:"iterations"`
	AvgMs      float64 `json:"avg_ms"`
	P50Ms      float64 `json:"p50_ms"`
	P95Ms      float64 `json:"p95_ms"`
	P99Ms      float64 `json:"p99_ms"`
}

// ProbeReport is the top-level JSON output.
type ProbeReport struct {
	Timestamp string        `json:"timestamp"`
	Hostname  string        `json:"hostname"`
	Results   []ProbeResult `json:"results"`
}

// ProbeExchange sends 1 warmup request then N measured requests to the endpoint.
// Failed or timed-out requests are excluded from statistics.
func ProbeExchange(ctx context.Context, endpoint ExchangeEndpoint, iterations int, timeout time.Duration) ProbeResult {
	client := &http.Client{Timeout: timeout}

	result := ProbeResult{
		Exchange:   endpoint.Exchange,
		Endpoint:   endpoint.Name,
		Iterations: iterations,
	}

	// Warmup: establish TCP/TLS, discard result
	doRequest(ctx, client, endpoint)

	var durations []time.Duration
	for i := range iterations {
		if ctx.Err() != nil {
			break
		}
		start := time.Now()
		err := doRequest(ctx, client, endpoint)
		elapsed := time.Since(start)

		if err != nil {
			fmt.Fprintf(os.Stderr, "  warn: %s iteration %d failed: %v\n", endpoint.Exchange, i, err)
			continue
		}
		durations = append(durations, elapsed)
	}

	result.Samples = len(durations)
	if len(durations) > 0 {
		result.AvgMs, result.P50Ms, result.P95Ms, result.P99Ms = percentiles(durations)
	}
	return result
}

// doRequest performs a single HTTP request and drains the response body.
func doRequest(ctx context.Context, client *http.Client, ep ExchangeEndpoint) error {
	method := ep.Method
	if method == "" {
		method = http.MethodGet
	}

	var body *strings.Reader
	if ep.Body != "" {
		body = strings.NewReader(ep.Body)
	}

	var req *http.Request
	var err error
	if body != nil {
		req, err = http.NewRequestWithContext(ctx, method, ep.URL, body)
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
	} else {
		req, err = http.NewRequestWithContext(ctx, method, ep.URL, nil)
		if err != nil {
			return err
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

// percentiles computes avg, p50, p95, p99 in milliseconds from a slice of durations.
func percentiles(durations []time.Duration) (avg, p50, p95, p99 float64) {
	n := len(durations)
	if n == 0 {
		return 0, 0, 0, 0
	}

	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })

	var total time.Duration
	for _, d := range durations {
		total += d
	}
	avg = float64(total.Microseconds()) / float64(n) / 1000.0
	p50 = msFromDuration(durations[pctIndex(n, 50)])
	p95 = msFromDuration(durations[pctIndex(n, 95)])
	p99 = msFromDuration(durations[pctIndex(n, 99)])
	return
}

func pctIndex(n, pct int) int {
	idx := (n*pct - 1) / 100
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	return idx
}

func msFromDuration(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000.0
}
