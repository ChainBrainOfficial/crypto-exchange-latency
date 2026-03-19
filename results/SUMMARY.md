# Exchange Latency Probe Results — 2026-03-17

Measured from 33 AWS regions (34 total, me-central-1/UAE throttled) against 33 exchange public endpoints.
Each region ran 20 iterations per endpoint from a t3.micro instance.

## Production Exchanges — Best Regions (P50)

### Binance (matching engine: Tokyo)

| Region | Location | P50 |
|--------|----------|-----|
| ap-northeast-1 | Tokyo | **8.4ms** |
| ap-northeast-3 | Osaka | 13.6ms |
| ap-east-2 | Taipei | 38.3ms |
| ap-northeast-2 | Seoul | 40.1ms |
| ap-east-1 | Hong Kong | 52.4ms |
| ap-southeast-1 | Singapore | 71.2ms |
| ap-southeast-5 | Malaysia | 78.4ms |
| ap-southeast-3 | Jakarta | 86.2ms |
| ap-southeast-7 | Thailand | 98.3ms |
| ap-southeast-2 | Sydney | 106.1ms |
| ca-west-1 | Calgary | 112.2ms |
| ap-south-2 | Hyderabad | 113.9ms |
| ap-south-1 | Mumbai | 130.8ms |
| ap-southeast-6 | New Zealand | 138.4ms |
| ap-southeast-4 | Melbourne | 140.7ms |
| ca-central-1 | Montreal | 159.1ms |
| mx-central-1 | Mexico | 162.7ms |
| me-south-1 | Bahrain | 168.8ms |
| eu-west-2 | London | 217.2ms |
| eu-south-1 | Milan | 220.5ms |
| eu-central-2 | Zurich | 223.1ms |
| eu-west-3 | Paris | 224.0ms |
| eu-west-1 | Ireland | 228.0ms |
| eu-central-1 | Frankfurt | 230.2ms |
| eu-south-2 | Spain | 233.5ms |
| eu-north-1 | Stockholm | 260.4ms |
| sa-east-1 | Sao Paulo | 261.3ms |
| il-central-1 | Tel Aviv | 273.3ms |
| af-south-1 | Cape Town | 288.6ms |
| us-east-1 | Virginia | **BLOCKED** |
| us-east-2 | Ohio | **BLOCKED** |
| us-west-1 | N. California | **BLOCKED** |
| us-west-2 | Oregon | **BLOCKED** |

**Note:** Binance geo-restricts US IP addresses (0/20 samples from US regions) — expected due to regulatory compliance (Binance.US is a separate entity).

### Bitfinex (CDN-distributed, fast globally)

| Region | Location | P50 |
|--------|----------|-----|
| ap-southeast-6 | New Zealand | **5.7ms** |
| mx-central-1 | Mexico | 6.3ms |
| ap-southeast-5 | Malaysia | 6.4ms |
| ap-southeast-3 | Jakarta | 7.4ms |
| us-east-2 | Ohio | 9.0ms |
| il-central-1 | Tel Aviv | 9.2ms |
| us-west-2 | Oregon | 10.5ms |
| eu-west-1 | Ireland | 11.0ms |
| ap-east-2 | Taipei | 11.6ms |
| af-south-1 | Cape Town | 14.0ms |
| eu-south-1 | Milan | 14.5ms |
| sa-east-1 | Sao Paulo | 14.5ms |
| ap-southeast-7 | Thailand | 14.5ms |
| eu-west-3 | Paris | 14.7ms |
| eu-west-2 | London | 16.1ms |
| us-west-1 | N. California | 16.4ms |
| ap-northeast-3 | Osaka | 16.4ms |
| eu-central-2 | Zurich | 16.6ms |
| ap-southeast-4 | Melbourne | 17.0ms |
| eu-north-1 | Stockholm | 17.2ms |
| ap-east-1 | Hong Kong | 17.3ms |
| ap-south-2 | Hyderabad | 17.4ms |
| me-south-1 | Bahrain | 17.7ms |
| us-east-1 | Virginia | 19.0ms |
| ap-southeast-2 | Sydney | 19.9ms |
| ca-central-1 | Montreal | 21.0ms |
| eu-central-1 | Frankfurt | 21.3ms |
| ap-northeast-2 | Seoul | 21.5ms |
| ap-northeast-1 | Tokyo | 21.6ms |
| ap-southeast-1 | Singapore | 22.1ms |
| eu-south-2 | Spain | 25.5ms |
| ca-west-1 | Calgary | 85.9ms |

**Warning:** Bitfinex uses a CDN (likely Cloudflare) for its public REST API. These numbers measure distance to the nearest CDN edge, NOT to the matching engine. The public endpoint is NOT a valid latency proxy for Bitfinex — unlike Binance/Kraken/Poloniex where public endpoints match order latency within 1-3%. Real order latency via WebSocket from Austria is ~33ms, suggesting the matching engine is in EU. To determine the true backend location, we'd need to run real WebSocket order tests from multiple regions.

### Kraken (matching engine: Ireland)

| Region | Location | P50 |
|--------|----------|-----|
| eu-west-1 | Ireland | **22.2ms** |
| eu-west-2 | London | 29.8ms |
| eu-west-3 | Paris | 30.7ms |
| eu-central-1 | Frankfurt | 35.8ms |
| eu-south-1 | Milan | 36.6ms |
| eu-central-2 | Zurich | 43.1ms |
| eu-south-2 | Spain | 50.5ms |
| eu-north-1 | Stockholm | 52.1ms |
| il-central-1 | Tel Aviv | 83.9ms |
| us-east-1 | Virginia | 99.2ms |
| ca-central-1 | Montreal | 105.4ms |
| us-east-2 | Ohio | 108.0ms |
| me-south-1 | Bahrain | 128.3ms |
| mx-central-1 | Mexico | 134.6ms |
| us-west-1 | N. California | 155.4ms |
| us-west-2 | Oregon | 165.2ms |
| ap-southeast-1 | Singapore | 190.2ms |
| ap-southeast-5 | Malaysia | 197.3ms |
| af-south-1 | Cape Town | 222.1ms |
| ap-east-1 | Hong Kong | 223.8ms |
| ap-southeast-7 | Thailand | 230.7ms |
| ca-west-1 | Calgary | 233.0ms |
| ap-northeast-2 | Seoul | 246.3ms |
| sa-east-1 | Sao Paulo | 255.0ms |
| ap-northeast-3 | Osaka | 265.5ms |
| ap-south-1 | Mumbai | 270.3ms |
| ap-northeast-1 | Tokyo | 273.9ms |
| ap-south-2 | Hyderabad | 275.2ms |
| ap-southeast-4 | Melbourne | 286.2ms |
| ap-southeast-3 | Jakarta | 288.2ms |
| ap-southeast-2 | Sydney | 294.3ms |
| ap-southeast-6 | New Zealand | 294.2ms |
| ap-east-2 | Taipei | 316.4ms |

### Poloniex (matching engine: Tokyo)

| Region | Location | P50 |
|--------|----------|-----|
| ap-northeast-1 | Tokyo | **36.3ms** |
| ap-northeast-3 | Osaka | 38.5ms |
| ap-northeast-2 | Seoul | 58.1ms |
| ap-east-2 | Taipei | 62.0ms |
| ap-east-1 | Hong Kong | 74.6ms |
| ap-southeast-1 | Singapore | 97.9ms |
| ap-southeast-5 | Malaysia | 102.7ms |
| ap-southeast-3 | Jakarta | 109.3ms |
| ap-southeast-7 | Thailand | 124.0ms |
| ap-southeast-2 | Sydney | 128.7ms |
| us-west-2 | Oregon | 129.8ms |
| us-west-1 | N. California | 132.5ms |
| ap-southeast-4 | Melbourne | 136.4ms |
| ap-south-2 | Hyderabad | 141.0ms |
| ap-south-1 | Mumbai | 149.6ms |
| ap-southeast-6 | New Zealand | 155.2ms |
| us-east-2 | Ohio | 167.8ms |
| mx-central-1 | Mexico | 181.5ms |
| us-east-1 | Virginia | 183.3ms |
| ca-central-1 | Montreal | 184.8ms |
| ca-west-1 | Calgary | 196.6ms |
| eu-central-1 | Frankfurt | 239.8ms |
| eu-west-3 | Paris | 243.7ms |
| eu-west-2 | London | 244.0ms |
| eu-central-2 | Zurich | 248.9ms |
| eu-south-1 | Milan | 250.4ms |
| eu-west-1 | Ireland | 255.5ms |
| eu-south-2 | Spain | 265.2ms |
| me-south-1 | Bahrain | 266.7ms |
| sa-east-1 | Sao Paulo | 286.6ms |
| il-central-1 | Tel Aviv | 290.0ms |
| eu-north-1 | Stockholm | 308.0ms |
| af-south-1 | Cape Town | 1120.8ms |

## Server Placement Recommendations

### Option A: Single Region — Tokyo (ap-northeast-1)

Best for Binance-heavy workloads. Optimizes the slowest exchange by 29x.

| Exchange | P50 from Tokyo | P50 from Austria | Change |
|----------|---------------|------------------|--------|
| Binance | **8ms** | 242ms | **-97%** |
| Poloniex | **36ms** | 279ms | **-87%** |
| Bitfinex | 22ms | 29ms | -24% |
| Kraken | 274ms | 56ms | +389% |

**Trade-off:** Kraken degrades significantly (274ms vs 56ms).

### Option B: Single Region — Ireland (eu-west-1)

Best balanced for EU exchanges. Keeps Kraken fast.

| Exchange | P50 from Ireland | P50 from Austria | Change |
|----------|-----------------|------------------|--------|
| Kraken | **22ms** | 56ms | **-61%** |
| Bitfinex | 11ms | 29ms | -62% |
| Binance | 228ms | 242ms | -6% |
| Poloniex | 256ms | 279ms | -8% |

**Trade-off:** Binance barely improves.

### Option C: Dual Region (Recommended)

Route Binance/Poloniex orders through Tokyo, Kraken/Bitfinex through Ireland.

| Exchange | Region | P50 | vs Austria |
|----------|--------|-----|------------|
| Binance | Tokyo | **8ms** | **-97%** |
| Poloniex | Tokyo | **36ms** | **-87%** |
| Kraken | Ireland | **22ms** | **-61%** |
| Bitfinex | Ireland | **11ms** | **-62%** |

**Total weighted improvement:** all 4 exchanges at <40ms P50 (vs 56-279ms today).

## Confirmed Exchange Infrastructure Locations

Cross-referenced: web research (Tardis.dev, official docs, blog posts, support pages) + latency triangulation from 33 AWS regions.

### Tier 1 (highest volume)

| Exchange | Confirmed Location | Cloud/DC | Evidence | Triangulation Match |
|----------|-------------------|----------|----------|-------------------|
| **Binance** | **Tokyo, Japan** | Reported as AWS ap-northeast-1 (Tardis.dev), but non-AWS providers match or beat AWS latency — hosting unclear | Tardis.dev, multiple studies | 6ms from Linode Tokyo, 8ms from AWS Tokyo |
| **Coinbase** | **Virginia, US** | AWS us-east-1 (spot); Equinix CH4 Aurora IL (derivatives) | Official docs, AWS case study | 31ms from Virginia — match |
| **Bybit** | **Singapore** | AWS ap-southeast-1 (apse1-az3) | Tardis.dev, Bybit docs | 6ms from Singapore — exact match |
| **OKX** | **Hong Kong** | Alibaba Cloud + AWS HK (multi-cloud) | Tardis.dev, Zenlayer case study | 11ms from HK — match |
| **Kraken** | **Dublin, Ireland** | AWS eu-west-1 (futures); own EU DC (spot, Beeks colo launching late 2025) | Tardis.dev, Kraken blog, Beeks partnership | 22ms from Ireland — exact match |
| **Bitfinex** | **Zug, Switzerland** | Own bare-metal (migrated from AWS in 2019), Market Synergy partnership | Bitfinex blog, Market Synergy | CDN hides location in probe; 33ms real order from Austria confirms EU |
| **HTX (Huobi)** | **Tokyo, Japan** | AWS ap-northeast-1 (inferred from outage correlation + latency) | AWS outage correlation | 6ms from Tokyo — exact match |
| **Gate.io** | **Tokyo, Japan** | AWS ap-northeast-1 + GCP asia-northeast1 | Tardis.dev | 4ms from Tokyo — exact match |
| **KuCoin** | **Tokyo, Japan** | AWS ap-northeast-1 + GCP asia-northeast1 | Tardis.dev, AWS outage correlation | 18ms from Tokyo — match |
| **MEXC** | **Tokyo, Japan** (probable) | AWS (outage correlation) | AWS outage correlation with Binance/KuCoin | 22ms from Tokyo — match |
| **Crypto.com** | **Singapore** (probable) | Unknown | Latency triangulation only | Fastest from Asia, matches Singapore pattern |

### Tier 2 (major)

| Exchange | Confirmed Location | Cloud/DC | Evidence | Triangulation Match |
|----------|-------------------|----------|----------|-------------------|
| **Poloniex** | **Tokyo, Japan** | Unknown | Latency triangulation | 36ms from Tokyo — match |
| **Bitstamp** | **Frankfurt, Germany** | AWS eu-central-1 | Tardis.dev | 10ms from Frankfurt — exact match |
| **Gemini** | **Secaucus, NJ, US** | Equinix NY5 | Official support page | 18ms from Virginia — match |
| **Bitget** | **Tokyo, Japan** (probable) | Unknown | Latency triangulation | Fastest from Asia, ~Tokyo pattern |
| **BingX** | **Singapore** (probable) | Huawei infrastructure, Cloudflare CDN | BingX colocation page | Fastest from Singapore region |
| **Deribit** | **Slough, UK** | Equinix LD4 (LD4:01:00S14) | Official support page — exact cage address | 10ms from London — exact match |
| **Phemex** | **Singapore** | AWS ap-southeast-1 | Tardis.dev | Fastest from Singapore — match |
| **BitMEX** | **Tokyo, Japan** (since Aug 2025) | AWS ap-northeast-1 (migrated from Dublin Aug 2025) | Official BitMEX blog | Fastest from Tokyo — match |
| **Upbit** | **Seoul, South Korea** | AWS ap-northeast-2 | AWS contract info, Korean press | Fastest from Seoul — match |
| **Bithumb** | **Seoul, South Korea** | Own IDC (not cloud) | Korean press | Fastest from Seoul — match |

### Tier 3 (mid-size) — latency triangulation only

| Exchange | Probable Location | Best Region (P50) | Evidence |
|----------|-------------------|-------------------|----------|
| **WhiteBIT** | **Frankfurt, Germany** | eu-central-1 (23ms) | Triangulation: 18km from Frankfurt Equinix FR |
| **CoinEx** | **Tokyo, Japan** | ap-northeast-1 (10ms) | Latency pattern matches Tokyo cluster |
| **LBank** | **EU/Asia border** | eu-central-1 (171ms) | Ambiguous — moderate from everywhere |
| **AscendEX** | **Tokyo, Japan** | ap-northeast-1 (13ms) | Clear Tokyo pattern |
| **BTSE** | **Tokyo, Japan** (probable) | ap-northeast-1 area | Asia-fastest pattern |
| **Bitrue** | **EU** (probable) | eu-central-1 (164ms) | Slightly EU-favoring |
| **XT.com** | **Singapore/Tokyo** | Mixed Asia | Scattered Asia pattern |
| **Toobit** | **Tokyo, Japan** (probable) | ap-northeast-1 area | Asia pattern |
| **Hashkey** | **Hong Kong** (probable) | Highly variable (CDN or unstable) | HQ in HK |
| **Backpack** | **Tokyo, Japan** (probable) | ap-northeast-1 (10ms) | Tokyo pattern |

### DEXes / Hybrid

| Exchange | Probable Location | Best Region (P50) | Evidence |
|----------|-------------------|-------------------|----------|
| **dYdX** | **US East** (probable) | ca-central-1 (209ms) | Indexer API, not matching engine |
| **Hyperliquid** | **Tokyo, Japan** (probable) | ap-northeast-1 area | Asia-fastest pattern |

### CDN Warning

| Exchange | Issue |
|----------|-------|
| **Bitfinex** | REST API behind Cloudflare CDN — public endpoint latency is NOT a proxy for matching engine latency. Real backend is in Zug, Switzerland (bare-metal). |
| **Hashkey** | Highly variable P50 across regions — possible CDN or load balancer interference |

## Multi-Provider Comparison (143 results, 9 providers)

### Binance — Top 10 fastest (all providers, measured)

| Rank | Provider | Location | P50 | Monthly Cost |
|------|----------|----------|-----|-------------|
| 1 | **Linode** | Tokyo 3 | **5.9ms** | $5/mo |
| 2 | **Vultr** | Tokyo | **6.3ms** | $6/mo |
| 3 | Linode | Tokyo 2 | 7.0ms | $5/mo |
| 4 | GCP | Tokyo | 7.9ms | ~$7/mo |
| 5 | Tencent | Tokyo | 8.1ms | ~$5/mo |
| 6 | AWS | Tokyo | 8.4ms | $7/mo |
| 7 | Linode | Osaka | 12.1ms | $5/mo |
| 8 | AWS | Osaka | 13.6ms | $7/mo |
| 9 | GCP | Osaka | 37.6ms | ~$7/mo |
| 10 | AWS | Taipei | 38.3ms | $7/mo |

### Kraken — Top 10 fastest (all providers, measured)

| Rank | Provider | Location | P50 | Monthly Cost |
|------|----------|----------|-----|-------------|
| 1 | **Vultr** | London | **19.9ms** | $6/mo |
| 2 | GCP | London | 21.5ms | ~$7/mo |
| 3 | AWS | Ireland | 22.2ms | $7/mo |
| 4 | Linode | London | 23.3ms | $5/mo |
| 5 | Linode | Amsterdam | 27.1ms | $5/mo |
| 6 | Vultr | Amsterdam | 28.1ms | $6/mo |
| 7 | Linode | Paris | 29.0ms | $5/mo |
| 8 | Linode | Paris 2 | 29.6ms | $5/mo |
| 9 | AWS | London | 29.8ms | $7/mo |
| 10 | AWS | Paris | 30.7ms | $7/mo |

### Poloniex — Top 10 fastest (all providers, measured)

| Rank | Provider | Location | P50 | Monthly Cost |
|------|----------|----------|-----|-------------|
| 1 | **Linode** | Tokyo 2 | **20.8ms** | $5/mo |
| 2 | Linode | Tokyo 3 | 20.9ms | $5/mo |
| 3 | GCP | Tokyo | 22.7ms | ~$7/mo |
| 4 | Vultr | Tokyo | 22.8ms | $6/mo |
| 5 | Tencent | Tokyo | 23.9ms | ~$5/mo |
| 6 | GCP | Osaka | 30.0ms | ~$7/mo |
| 7 | Linode | Osaka | 30.4ms | $5/mo |
| 8 | AWS | Tokyo | 36.3ms | $7/mo |
| 9 | AWS | Osaka | 38.5ms | $7/mo |
| 10 | GCP | Seoul | 48.7ms | ~$7/mo |

### Bitfinex — CDN (not usable for placement decisions)

Bitfinex REST API is behind Cloudflare CDN. All measurements reflect CDN edge proximity, not matching engine proximity. Real backend is in Zug, Switzerland. See CDN Warning section.

### Optimal Setup per Exchange (measured, not estimated)

| Exchange | Best Provider | Location | P50 | Cost |
|----------|-------------|----------|-----|------|
| **Binance** | Linode | Tokyo 3 | **5.9ms** | $5/mo |
| **Poloniex** | Linode | Tokyo 2 | **20.8ms** | $5/mo |
| **Kraken** | Vultr | London | **19.9ms** | $6/mo |
| **Bitfinex** | (needs WebSocket test from Zurich) | — | — | — |

## Provider Assessment

### Tested Providers

| Provider | Regions Tested | Best for | API Quality | Onboarding Friction | Notes |
|----------|---------------|----------|-------------|-------------------|-------|
| **AWS** | 33 | Widest coverage, reference baseline | Excellent (CLI + API) | Medium (IAM setup) | Binance blocked from US regions |
| **GCP** | 41 | Most regions (43), $300 free credits | Good (gcloud CLI) | Medium (org policies, API enable) | e2-micro often exhausted in Asia |
| **Linode/Akamai** | 28 | Tokyo 3 (5.9ms Binance — fastest measured) | Good (REST API) | Low (CC only) | 3 Tokyo DCs, best coverage |
| **Tencent Cloud** | 11 | Asia coverage (Tokyo, HK, Singapore, Seoul) | OK (complex signing) | Medium (deposit required) | Mainland China needs ID verification |
| **Zenlayer** | 11 | SE Asia unique coverage (Manila, Hanoi, KL) | Poor (no terminate via API) | Medium (deposit, trial limits) | No Tokyo; good for SE Asia |
| **Vultr** | 8 | Tokyo (6.3ms Binance), London (20ms Kraken) | Good (REST API) | Low (CC only, no KYC) | Best cost/latency ratio |
| **OVH** | 5 | EU coverage only | Poor (complex signed auth) | High (subsidiary confusion, KYC) | No Asia DCs, CA/EU portal split |
| **UpCloud** | 4 | EU company (Finland), Singapore + Sydney | Good (REST API) | Low | Trial quota limits (2 CPU max) |
| **Hetzner** | 2 | Budget EU (€4/mo) | Good (REST API) | Medium (KYC required) | No Tokyo/London DC |

### Skipped Providers (future reference)

| Provider | Why Interesting | Why Skipped | Tokyo | Singapore | Signup URL |
|----------|----------------|-------------|-------|-----------|-----------|
| **Azure** | 60+ regions, $200 free credits, enterprise grade | Virtual card rejected at signup | Yes | Yes | portal.azure.com |
| **DigitalOcean** | Popular, good API, 14 regions | Account permissions broken (GraphQL errors), token creation fails | Yes | Yes | cloud.digitalocean.com |
| **Alibaba Cloud** | OKX runs on it (HK); strongest Asian footprint | Account login/password recovery broken | Yes | Yes | alibabacloud.com |
| **Oracle Cloud (OCI)** | Generous free tier, Tokyo + Osaka | Virtual card rejected at signup | Yes | Yes | cloud.oracle.com |
| **Equinix Metal** | Bare-metal in exact exchange buildings (TY2, LD4) | Not accepting new signups (2026-03) | Yes | Yes | console.equinix.com |
| **Contabo** | Very cheap (~€4/mo), Tokyo, Singapore | API product IDs undocumented, instance creation fails | Yes | Yes | contabo.com |
| **Kamatera** | Hong Kong, Tokyo, 24 DCs | API poorly documented, image listing endpoint unknown | Yes | Yes | kamatera.com |
| **Latitude.sh** | 20 cities incl Tokyo, Singapore | Bare metal only, no hourly billing | Yes | Yes | latitude.sh |
| **Scaleway** | EU company (France), good API | No Asia DCs, low priority | No | No | scaleway.com |
| **Cherry Servers** | EU-focused, 6 regions | No Tokyo, low priority | No | Yes | cherryservers.com |
| **Leaseweb** | Singapore, Hong Kong, US | Not attempted | No | Yes | leaseweb.com |
| **Servers.com** | Singapore, Amsterdam | Not attempted | No | Yes | servers.com |

### Production Server Pricing (2 vCPU, 4GB RAM, ~40GB SSD)

Minimum specs for running ChainBrain private stack (comparable to Hetzner CX23):

| Provider | Plan | Tokyo/mo | London/mo | Binance P50 | Kraken P50 | Notes |
|----------|------|----------|-----------|-------------|------------|-------|
| **Linode** | g6-standard-2 | **$12/mo** | **$12/mo** | **5.9ms** | 23.3ms | Best value + speed |
| **Tencent** | S5.MEDIUM4 | ~$15/mo | N/A | 8.1ms | N/A | Deposit required |
| **Vultr** | vc2-2c-4gb | $24/mo | $24/mo | 6.3ms | **19.9ms** | Easy onboarding |
| **GCP** | e2-medium | ~$25/mo | ~$25/mo | 7.9ms | 21.5ms | $300 free credits |
| **UpCloud** | 2C/4G plan | N/A | ~$26/mo | N/A | ~25ms | No Tokyo DC |
| **Zenlayer** | z2a.cpu.2 | N/A | ~$27/mo | N/A | ~30ms | No Tokyo; SE Asia focus |
| **AWS** | t3.medium | ~$30/mo | ~$30/mo | 8.4ms | 22.2ms | + storage costs |
| **OVH** | d2-4 | N/A | N/A | N/A | ~31ms | EU only |
| **Hetzner** | CX23 | N/A | N/A | 230ms | 39ms | **€4.51/mo** but no Tokyo/London |

### Provider Selection for Customer Deployments

**For Binance-focused customers (recommended default):**
- **Linode Tokyo** — fastest measured (5.9ms), $12/mo for production spec, easy API, no KYC
- Alternative: Vultr Tokyo — 6.3ms, $24/mo

**For Kraken-focused customers:**
- **Vultr London** — fastest measured (19.9ms), $24/mo
- Alternative: Linode London — 23.3ms, $12/mo (better value)

**For multi-exchange customers (dual-region):**
- Linode Tokyo ($12/mo) + Linode London ($12/mo) = **$24/mo total**, sub-25ms to Binance/Poloniex/Kraken
- Alternative: Linode Tokyo + Vultr London = $36/mo (slightly faster Kraken)

**For budget-conscious customers (EU only):**
- Hetzner Nuremberg — €4.51/mo, Kraken 39ms, Binance 234ms
- Cheapest option but poor Binance latency

## Current Baseline (Austria, real order placement)

All values are **order-to-ack round-trips** (send order/cancel → receive exchange confirmation). Market exposure (one-way) is approximately half.

| Exchange | Order-to-Ack P50 | Cancel P50 | Place + Cancel |
|----------|-----------------|------------|----------------|
| Bitfinex | ~33ms | ~33ms | ~66ms |
| Kraken | ~57ms | ~59ms | ~116ms |
| Binance | ~245ms | ~243ms | ~488ms |
| Poloniex | ~288ms | ~282ms | ~569ms |

## Methodology

- **Tool:** `cmd/latency-probe` — standalone Go binary, stdlib only, zero credentials
- **Exchanges probed:** 33 (all major CEXes + 2 DEXes)
- **Endpoints:** public health/time endpoints (validated to match order latency within 1-3% for non-CDN exchanges)
- **Per region:** 20 iterations, 1 warmup request, 10s timeout per request
- **Providers:** AWS (33), GCP (41), Linode (28), Tencent (11), Zenlayer (11), Vultr (8), OVH (5), UpCloud (4), Hetzner (2)
- **Total:** 143 valid result files across 9 providers
- **Server location research:** Tardis.dev docs, official exchange support pages, blog posts, AWS outage correlations, Zenlayer/Market Synergy case studies
- **Triangulation:** least-squares fit of latency vs geographic distance, assuming fiber speed = 200km/ms round-trip
- **Date:** 2026-03-17 / 2026-03-18
- **Results directory:** `cmd/latency-probe/results/*.json` (one file per provider-region)

## Sources

- [Binance on AWS Tokyo — Tardis.dev](https://docs.tardis.dev/historical-data-details/binance)
- [Binance Futures on AWS Tokyo — Tardis.dev](https://docs.tardis.dev/historical-data-details/binance-futures)
- [Bitfinex bare-metal migration to Switzerland](https://medium.com/bitfinex/bitfinex-and-ethfinex-successfully-migrated-to-dedicated-bare-metal-servers-8a5053a630da)
- [Bitfinex + Market Synergy colocation](https://blog.bitfinex.com/announcements/market-synergy-institutional-cryptocurrency/)
- [Kraken colocation with Beeks](https://blog.kraken.com/news/colocation)
- [Kraken Futures on AWS Dublin — Tardis.dev](https://docs.tardis.dev/historical-data-details/cryptofacilities)
- [Bybit on AWS Singapore — Tardis.dev](https://docs.tardis.dev/historical-data-details/bybit)
- [OKX on Alibaba Cloud HK + Zenlayer](https://zenlayer.medium.com/case-study-okx-cuts-inter-cloud-latency-to-2-ms-with-zenlayer-cloud-networking-3403ad7b5141)
- [Deribit matching engine at Equinix LD4](https://support.deribit.com/hc/en-us/articles/25944617582877-Server-Infrastructure)
- [Gemini at Equinix NY5](https://support.gemini.com/hc/en-us/articles/204732895-Where-s-the-best-place-to-locate-my-server-for-minimum-API-latency)
- [Coinbase on AWS us-east-1](https://docs.cdp.coinbase.com/exchange/introduction/systems-operations)
- [Coinbase Derivatives at Equinix CH4/NY5](https://help.coinbase.com/en/derivatives/connectivity/data-center-locations)
- [BitMEX migration to AWS Tokyo (Aug 2025)](https://www.bitmex.com/blog/datacentre-migration-aws-tokyo)
- [Bitstamp on AWS Frankfurt — Tardis.dev](https://docs.tardis.dev/historical-data-details/bitstamp)
- [Gate.io on AWS Tokyo — Tardis.dev](https://docs.tardis.dev/historical-data-details/gate-io)
- [KuCoin on AWS Tokyo — Tardis.dev](https://docs.tardis.dev/historical-data-details/kucoin)
- [Phemex on AWS Singapore — Tardis.dev](https://docs.tardis.dev/historical-data-details/phemex)
- [BitMEX on AWS — Tardis.dev](https://docs.tardis.dev/historical-data-details/bitmex)
- [Geographic Latency in Crypto — Eli Williams](https://elitwilliams.medium.com/geographic-latency-in-crypto-how-to-optimally-co-locate-your-aws-trading-server-to-any-exchange-58965ea173a8)
- [AWS NRT4 in Equinix TY2](https://baxtel.com/data-center/aws-nrt4)
- [Bitstamp AWS case study](https://aws.amazon.com/solutions/case-studies/bitstamp/)
- [AWS crypto market-making latency blog](https://aws.amazon.com/blogs/industries/crypto-market-making-latency-and-amazon-ec2-shared-placement-groups/)
