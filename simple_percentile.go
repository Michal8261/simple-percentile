package simple_percentile

import (
	"math"
	"sort"
)

// PercentileTracker tracks a stream of float64 values and answers p50, p90, p99 queries.
// It uses a sorted sample reservoir of a fixed capacity to keep memory bounded while
// approximating percentiles. When the reservoir is full, new values replace a random
// existing value with probability capacity/count. This is the classic reservoir sampling
// algorithm, which gives a uniform random sample of the stream at any point.
type PercentileTracker struct {
	capacity int
	values   []float64
	count    int // total number of values seen, including those not stored in the reservoir
}

// New creates a PercentileTracker with the given reservoir capacity.
// Capacity must be positive; if capacity <= 0, it panics.
func New(capacity int) *PercentileTracker {
	if capacity <= 0 {
		panic("simple-percentile: capacity must be positive")
	}
	return &PercentileTracker{
		capacity: capacity,
		values:   make([]float64, 0, capacity),
	}
}

// Add inserts a value into the tracker. If the reservoir is not yet full, the value is
// stored directly. Otherwise, the value replaces a random element of the reservoir with
// probability capacity/count, where count is the number of values seen so far (including
// this one). This maintains a uniform random sample of the stream.
func (t *PercentileTracker) Add(v float64) {
	t.count++
	if len(t.values) < t.capacity {
		t.values = append(t.values, v)
		return
	}
	// Reservoir sampling: replace a random element with probability capacity/count.
	// We use the standard algorithm: pick a random index in [0, count), and if it is
	// less than capacity, replace that element. This is equivalent to the probability
	// formulation and avoids floating-point issues.
	idx := int(math.Floor(float64(t.count) * pseudoRandom()))
	if idx < t.capacity {
		t.values[idx] = v
	}
}

// pseudoRandom returns a deterministic pseudo-random float64 in [0, 1).
// It is used instead of math/rand to keep the library dependency-free and
// to make tests deterministic. The sequence is based on a simple linear
// congruential generator. This is not cryptographically secure and is only
// used for reservoir sampling, where statistical quality is sufficient.
func pseudoRandom() float64 {
	// Use a fixed seed and a simple LCG. The constants are from Numerical Recipes.
	// We keep a package-level state, but since Add is not safe for concurrent use
	// anyway, this is fine. For reproducibility in tests, the state starts at a
	// fixed value.
	pseudoState = (1664525*pseudoState + 1013904223) & 0xFFFFFFFF
	return float64(pseudoState) / float64(0x100000000)
}

var pseudoState uint32 = 12345

// Query returns the p-th percentile of the values seen so far, where p is in [0, 100].
// If no values have been added, it returns NaN. The percentile is computed from the
// current reservoir sample using linear interpolation between closest ranks.
// The definition used is the same as numpy's default 'linear' interpolation:
// for a sorted sample of size n, the index is (p/100)*(n-1), and the result is
// interpolated between the two nearest values.
func (t *PercentileTracker) Query(p float64) float64 {
	if t.count == 0 {
		return math.NaN()
	}
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	n := len(t.values)
	if n == 0 {
		return math.NaN()
	}
	// Make a sorted copy to avoid mutating the reservoir order, which would bias
	// future reservoir sampling? Actually reservoir sampling assumes the reservoir
	// is unsorted; sorting it in place would break the uniform sampling property.
	// So we sort a copy.
	sorted := make([]float64, n)
	copy(sorted, t.values)
	sort.Float64s(sorted)

	// Linear interpolation between closest ranks.
	rank := (p / 100.0) * float64(n-1)
	lower := int(math.Floor(rank))
	upper := int(math.Ceil(rank))
	if lower < 0 {
		lower = 0
	}
	if upper >= n {
		upper = n - 1
	}
	if lower == upper {
		return sorted[lower]
	}
	frac := rank - float64(lower)
	return sorted[lower]*(1-frac) + sorted[upper]*frac
}

// P50 returns the 50th percentile (median).
func (t *PercentileTracker) P50() float64 {
	return t.Query(50)
}

// P90 returns the 90th percentile.
func (t *PercentileTracker) P90() float64 {
	return t.Query(90)
}

// P99 returns the 99th percentile.
func (t *PercentileTracker) P99() float64 {
	return t.Query(99)
}

// Count returns the total number of values added, including those that were not
// retained in the reservoir.
func (t *PercentileTracker) Count() int {
	return t.count
}

// Reset clears the tracker, removing all values and resetting the count to zero.
func (t *PercentileTracker) Reset() {
	t.values = t.values[:0]
	t.count = 0
}
