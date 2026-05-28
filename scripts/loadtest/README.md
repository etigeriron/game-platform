# Load Test Guide

## Prerequisites

- [k6](https://k6.io/docs/get-started/installation/) installed

### macOS
brew install k6

### Linux
sudo gpg -k
sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D68
echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | sudo tee /etc/apt/sources.list.d/k6.list
sudo apt-get update && sudo apt-get install k6

## Running Tests

### All scenarios (smoke + load + stress + rate limit)
k6 run scripts/loadtest/k6-scenario.js

### With custom configuration
k6 run -e BASE_URL=http://localhost:51311 -e GAME_ID=your-game-uuid scripts/loadtest/k6-scenario.js

### Run specific scenario only
k6 run --scenario smoke scripts/loadtest/k6-scenario.js
k6 run --scenario load scripts/loadtest/k6-scenario.js
k6 run --scenario stress scripts/loadtest/k6-scenario.js

### Save results to JSON
k6 run --out json=results.json scripts/loadtest/k6-scenario.js

## Performance Targets

| Metric | Target |
|--------|--------|
| p95 response time | < 500ms |
| p99 response time | < 1000ms |
| Error rate | < 10% |
| Auth endpoint p95 | < 200ms |
| Banner endpoint p95 | < 100ms |

## Rate Limit Verification

In the rate_limit scenario, the test sends 150 RPS against a 100 RPS limit.
Expected: approximately 33% of requests should receive HTTP 429 responses.
