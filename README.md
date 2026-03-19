# Crypto Exchange Latency Probe

A lightweight tool for measuring API latency to cryptocurrency exchanges from any server location. Probe 33 exchanges with a single static binary — zero credentials required.

## Why

Exchange matching engines are located in specific datacenters around the world. The distance between your trading server and the exchange directly impacts execution quality: order placement latency, fill rates, and slippage.

We built this tool to empirically determine where exchanges are hosted and find the optimal server placement for trading infrastructure.

## Results (March 2026)

We measured latency from **143 server locations across 9 cloud providers** (AWS, GCP, Linode, Vultr, Tencent, Zenlayer, OVH, UpCloud, Hetzner). Key findings:

### Where Exchanges Are

| Exchange | Location | Best Measured Latency |
|----------|----------|---------------------|
| **Binance** | Tokyo, Japan | 5.9ms (Linode Tokyo) |
| **Kraken** | Dublin, Ireland | 19.9ms (Vultr London) |
| **Coinbase** | Virginia, US | 17.8ms (Linode Newark) |
| **Bybit** | Singapore | 6.4ms (AWS Singapore) |
| **OKX** | Hong Kong | 11.1ms (AWS Hong Kong) |
| **Deribit** | Slough, UK (Equinix LD4) | 10.0ms (AWS London) |
| **HTX** | Tokyo, Japan | 5.9ms (Linode Tokyo) |
| **Gate.io** | Tokyo, Japan | 4.2ms (AWS Tokyo) |
| **Bitstamp** | Frankfurt, Germany | 9.5ms (Hetzner Nuremberg) |

Most major exchanges cluster in **Tokyo** (Binance, HTX, Gate.io, KuCoin, MEXC, Poloniex, BitMEX, and more).

### Optimal Server Placement

| Priority | Best Location | Key Exchanges | Best Provider | Cost |
|----------|--------------|---------------|---------------|------|
| Binance-heavy | **Tokyo** | Binance (6ms), Poloniex (21ms), HTX (6ms) | Linode | $12/mo |
| Kraken-heavy | **London** | Kraken (20ms), Deribit (10ms) | Vultr | $24/mo |
| Multi-exchange | **Tokyo + London** | All < 25ms | Linode + Vultr | $24-36/mo |

### Notable Findings

- **You don't need AWS for optimal Binance latency** — Linode (5.9ms) beats AWS (8.4ms) in Tokyo at less than half the price. Expensive colocation is not required for single-digit millisecond latency.
- **Bitfinex public API latency is misleading** — Cloudflare CDN shows 5.7ms from New Zealand, but real order latency is 33ms from nearby Europe. The matching engine is in Zug, Switzerland.
- **BitMEX migrated from Dublin to Tokyo** (Aug 2025) — confirmed by our measurements

Full analysis: [`results/SUMMARY.md`](results/SUMMARY.md)

Raw data: [`results/*.json`](results/) (143 files, one per provider-region)

## Quick Start

```bash
# Build (Go 1.22+, stdlib only, zero dependencies)
go build -o latency-probe .

# Run from any server
./latency-probe -iterations 20 -output table
```

Output:
```
Exchange     Endpoint                            Avg      P50      P95      P99   Samples
-------------------------------------------------------------------------------------------
binance      GET /api/v3/ping                   6.3ms    6.1ms    7.2ms    8.1ms    20/20
kraken       GET /0/public/Time                57.4ms   56.8ms   59.1ms   60.2ms    20/20
bitfinex     GET /v2/platform/status           25.0ms   24.6ms   26.3ms   27.1ms    20/20
...
```

## Usage

```
Usage of latency-probe:
  -iterations int     Requests per endpoint (default 20)
  -timeout duration   Per-request timeout (default 10s)
  -output string      Output format: json or table (default "table")
  -exchanges string   Comma-separated: binance,kraken,... or "all" (default "all")
  -merge string       Glob pattern for JSON files to merge into comparison table
```

### Probe from your server

```bash
# Table output (human-readable)
./latency-probe -iterations 20 -output table

# JSON output (machine-readable)
./latency-probe -iterations 20 -output json > results/my-server.json

# Probe specific exchanges only
./latency-probe -exchanges binance,kraken,okx -iterations 20
```

### Compare multiple locations

```bash
# After collecting JSON from multiple servers:
./latency-probe -merge "results/*.json"
```

### Cross-compile for remote servers

```bash
# Build static Linux binary (runs anywhere)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o latency-probe .

# Upload to any server and run
scp latency-probe user@server:/tmp/
ssh user@server "/tmp/latency-probe -iterations 20 -output json" > results/server-name.json
```

## Exchanges Probed (33)

**Tier 1:** Binance, Coinbase, Bybit, OKX, Kraken, Bitfinex, HTX, Gate.io, KuCoin, MEXC, Crypto.com

**Tier 2:** Poloniex, Bitstamp, Gemini, Bitget, BingX, Deribit, Phemex, BitMEX, Upbit, Bithumb

**Tier 3:** WhiteBIT, CoinEx, LBank, AscendEX, BTSE, Bitrue, XT.com, Toobit, Hashkey, Backpack

**DEXes:** dYdX, Hyperliquid

## How It Works

The tool sends HTTP requests to each exchange's public API endpoint (e.g., `GET /api/v3/ping` for Binance) and measures round-trip time. One warmup request establishes the TCP/TLS connection; subsequent requests are measured.

**Validation:** We confirmed that public endpoint latency matches real order placement latency within 1-3% for most exchanges (except CDN-fronted ones like Bitfinex). The bottleneck is network round-trip, not order processing.

## Contributing

To add a new exchange, add an entry to `defaultEndpoints` in `probe.go`:

```go
{"exchange-name", "GET /endpoint", "https://api.exchange.com/endpoint", "", ""},
```

For POST endpoints (e.g., Hyperliquid):

```go
{"exchange-name", "POST /endpoint", "https://api.exchange.com/endpoint", "POST", `{"type":"meta"}`},
```

## License

MIT

## About

Built by [ChainBrain](https://chainbrain.fi) — crypto portfolio management. We use this tool to optimize execution quality for our customers.

Contact: support@chainbrain.fi
