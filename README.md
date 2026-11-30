# simple-percentile

A Go library that tracks a stream of float64 values and answers p50, p90, and p99 queries using a sorted sample reservoir.

## Usage

```go
package main

import (
	"fmt"
	"simple-percentile"
)

func main() {
	tracker := simple_percentile.New(1000)
	for i := 0; i < 10000; i++ {
		tracker.Add(float64(i))
	}
	fmt.Printf("p50: %.2f\n", tracker.P50())
	fmt.Printf("p90: %.2f\n", tracker.P90())
	fmt.Printf("p99: %.2f\n", tracker.P99())
	fmt.Printf("count: %d\n", tracker.Count())
}
```

## Why this library exists

Computing exact percentiles over a large stream requires storing every value, which is often impossible. This library uses reservoir sampling to keep a fixed-size random sample of the stream, giving approximate percentiles with bounded memory. The trade-off is accuracy versus memory: with a larger reservoir, the estimates are closer to the true percentiles. The reservoir sampling implementation is deterministic (it uses a fixed-seed pseudo-random generator) so that tests are reproducible, but this means the sequence of replacements is not truly random across runs. For most monitoring and analytics use cases, this is acceptable.

## Awkward edge

The percentile definition uses linear interpolation between closest ranks, matching numpy's default. This means that for a small number of values, the result may not be one of the input values. For example, with values [1,2,3,4,5], p50 is 3, but with [1,2,3,4], p50 is 2.5. Also, when the tracker is empty, all percentile queries return NaN. The reservoir capacity must be positive; `New` panics otherwise.
