package simple_percentile

import (
	"math"
	"testing"
)

func almostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) < eps
}

func TestEmptyTracker(t *testing.T) {
	tracker := New(10)
	if !math.IsNaN(tracker.P50()) {
		t.Errorf("P50 on empty tracker should be NaN, got %v", tracker.P50())
	}
	if !math.IsNaN(tracker.P90()) {
		t.Errorf("P90 on empty tracker should be NaN, got %v", tracker.P90())
	}
	if !math.IsNaN(tracker.P99()) {
		t.Errorf("P99 on empty tracker should be NaN, got %v", tracker.P99())
	}
	if tracker.Count() != 0 {
		t.Errorf("Count on empty tracker should be 0, got %d", tracker.Count())
	}
}

func TestSingleValue(t *testing.T) {
	tracker := New(10)
	tracker.Add(42.0)
	if got := tracker.P50(); got != 42.0 {
		t.Errorf("P50 = %v, want 42.0", got)
	}
	if got := tracker.P90(); got != 42.0 {
		t.Errorf("P90 = %v, want 42.0", got)
	}
	if got := tracker.P99(); got != 42.0 {
		t.Errorf("P99 = %v, want 42.0", got)
	}
	if tracker.Count() != 1 {
		t.Errorf("Count = %d, want 1", tracker.Count())
	}
}

func TestExactPercentilesWithSmallReservoir(t *testing.T) {
	// With capacity >= number of values, the reservoir holds all values,
	// so percentiles are exact.
	tracker := New(100)
	values := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	for _, v := range values {
		tracker.Add(v)
	}
	// p50 with linear interpolation: rank = 0.5 * 9 = 4.5 -> between index 4 (5) and 5 (6) -> 5.5
	if got := tracker.P50(); !almostEqual(got, 5.5, 1e-9) {
		t.Errorf("P50 = %v, want 5.5", got)
	}
	// p90: rank = 0.9 * 9 = 8.1 -> between index 8 (9) and 9 (10) -> 9.1
	if got := tracker.P90(); !almostEqual(got, 9.1, 1e-9) {
		t.Errorf("P90 = %v, want 9.1", got)
	}
	// p99: rank = 0.99 * 9 = 8.91 -> between 9 and 10 -> 9.91
	if got := tracker.P99(); !almostEqual(got, 9.91, 1e-9) {
		t.Errorf("P99 = %v, want 9.91", got)
	}
}

func TestReservoirSampling(t *testing.T) {
	// With capacity smaller than the number of values, the reservoir will
	// be a subset. We can only test that the tracker returns something
	// reasonable and that the count is correct.
	tracker := New(10)
	for i := 0; i < 100; i++ {
		tracker.Add(float64(i))
	}
	if tracker.Count() != 100 {
		t.Errorf("Count = %d, want 100", tracker.Count())
	}
	// The reservoir size should be 10.
	if len(tracker.values) != 10 {
		t.Errorf("Reservoir size = %d, want 10", len(tracker.values))
	}
	// The percentiles should be within the range of values seen.
	p50 := tracker.P50()
	if p50 < 0 || p50 > 99 {
		t.Errorf("P50 = %v, out of range [0, 99]", p50)
	}
}

func TestReset(t *testing.T) {
	tracker := New(10)
	tracker.Add(1)
	tracker.Add(2)
	tracker.Reset()
	if tracker.Count() != 0 {
		t.Errorf("Count after Reset = %d, want 0", tracker.Count())
	}
	if !math.IsNaN(tracker.P50()) {
		t.Errorf("P50 after Reset should be NaN, got %v", tracker.P50())
	}
	if len(tracker.values) != 0 {
		t.Errorf("Reservoir length after Reset = %d, want 0", len(tracker.values))
	}
}

func TestQueryClamping(t *testing.T) {
	tracker := New(10)
	tracker.Add(1)
	tracker.Add(2)
	tracker.Add(3)
	tracker.Add(4)
	tracker.Add(5)
	// p < 0 should be treated as p=0
	if got := tracker.Query(-10); got != 1 {
		t.Errorf("Query(-10) = %v, want 1", got)
	}
	// p > 100 should be treated as p=100
	if got := tracker.Query(110); got != 5 {
		t.Errorf("Query(110) = %v, want 5", got)
	}
}

func TestNewPanicsOnZeroCapacity(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("New(0) did not panic")
		}
	}()
	New(0)
}

func TestNewPanicsOnNegativeCapacity(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("New(-5) did not panic")
		}
	}()
	New(-5)
}

func TestP50P90P99(t *testing.T) {
	tracker := New(10)
	for i := 1; i <= 100; i++ {
		tracker.Add(float64(i))
	}
	// With reservoir sampling, the exact values depend on the random sequence.
	// We can only check that they are within the range and ordered.
	p50 := tracker.P50()
	p90 := tracker.P90()
	p99 := tracker.P99()
	if p50 > p90 || p90 > p99 {
		t.Errorf("Percentiles not ordered: P50=%v, P90=%v, P99=%v", p50, p90, p99)
	}
	if p50 < 1 || p50 > 100 {
		t.Errorf("P50 = %v, out of range [1, 100]", p50)
	}
}
