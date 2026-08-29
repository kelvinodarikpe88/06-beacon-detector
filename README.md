# beacon-detector — Low-Jitter C2 Beacon Hunter (Go)

Flags periodic connections (C2 beaconing) in flow logs by measuring interval
regularity — the "every 60s ± 5s" signature. Ships with a sample flows.csv.

## Quick start
```bash
go test ./...
go run . --flows flows.csv --min-count 5 --jitter 0.25
# → BEACON 10.0.0.5 -> 203.0.113.7  count=6  interval=60.0s  jitter=0.00
```

## Method
Group flows by (src,dst) → sort timestamps → interval deltas → mean and
stddev → flag pairs with stddev/mean below the jitter threshold.
Same logic as the KQL hunt in the playbook, as a reusable CLI tool.

## Learned
- Jitter ratio beats raw frequency — slow beacons (1/day) are the sneaky ones.
