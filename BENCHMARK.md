# Local trade ledger

Run go run ./cmd/measure in the configured app root. docs/raw.json retains environment metadata and microsecond samples for 1,000 complete trades including 500 waivers. Nearest-rank percentiles below include durable transactions. Each list reads all 1,000 histories. No network, Fabric or rendering time included.

| Operation | Count | p50 µs | p95 µs | p99 µs |
|---|---:|---:|---:|---:|
| Request | 1000 | 5839 | 12476 | 24465 |
| Issue | 1000 | 5846 | 13366 | 25844 |
| Confirm | 1000 | 5803 | 12525 | 21057 |
| Ship | 1000 | 6035 | 12136 | 21731 |
| Present | 1000 | 5902 | 11312 | 20672 |
| Waive | 500 | 5848 | 12980 | 25637 |
| Approve | 2000 | 5822 | 11803 | 22917 |
| Settle | 1000 | 5781 | 12964 | 24650 |
| Portfolio | 50 | 35106 | 54265 | 86053 |

The committed JSON is a snapshot. A new run writes `.runtime/bench-*/raw.json` in a separate directory.
