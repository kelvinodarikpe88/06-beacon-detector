package main

// beacon-detector: reads a CSV (ts,src_ip,dst_ip,bytes) and flags low-jitter
// periodic connections — the classic C2 beaconing signature.
// Usage: go run . --flows flows.csv --min-count 5 --jitter 0.25

import (
    "encoding/csv"
    "flag"
    "fmt"
    "math"
    "os"
    "sort"
    "strconv"
)

type pairKey struct{ src, dst string }

type hit struct {
    k         pairKey
    mean, std float64
    count     int
}

// stats computes mean and stddev of interval deltas.
func stats(deltas []float64) (mean, sd float64) {
    if len(deltas) == 0 {
        return 0, 0
    }
    sum := 0.0
    for _, d := range deltas {
        sum += d
    }
    mean = sum / float64(len(deltas))
    variance := 0.0
    for _, d := range deltas {
        variance += (d - mean) * (d - mean)
    }
    variance /= float64(len(deltas))
    return mean, math.Sqrt(variance)
}

func main() {
    flowsPath := flag.String("flows", "flows.csv", "CSV: ts,src,dst,bytes")
    minCount := flag.Int("min-count", 5, "minimum flows to a destination")
    maxJitter := flag.Float64("jitter", 0.25, "max stddev/mean ratio (low = beacon)")
    flag.Parse()

    f, err := os.Open(*flowsPath)
    if err != nil {
        panic(err)
    }
    defer f.Close()

    r := csv.NewReader(f)
    recs, err := r.ReadAll()
    if err != nil {
        panic(err)
    }

    times := map[pairKey][]float64{}
    for _, rec := range recs[1:] {
        if len(rec) < 4 {
            continue
        }
        ts, err := strconv.ParseFloat(rec[0], 64)
        if err != nil {
            continue
        }
        k := pairKey{rec[1], rec[2]}
        times[k] = append(times[k], ts)
    }

    var hits []hit
    for k, ts := range times {
        if len(ts) < *minCount {
            continue
        }
        sort.Float64s(ts)
        var deltas []float64
        for i := 1; i < len(ts); i++ {
            deltas = append(deltas, ts[i]-ts[i-1])
        }
        m, sd := stats(deltas)
        if m > 0 && sd/m <= *maxJitter {
            hits = append(hits, hit{k, m, sd, len(ts)})
        }
    }
    sort.Slice(hits, func(i, j int) bool { return hits[i].count > hits[j].count })
    for _, h := range hits {
        fmt.Printf("BEACON %s -> %s  count=%d  interval=%.1fs  jitter=%.2f\n",
            h.k.src, h.k.dst, h.count, h.mean, h.std/h.mean)
    }
    if len(hits) == 0 {
        fmt.Println("no beaconing detected")
    }
}
