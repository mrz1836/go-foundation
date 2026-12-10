package clock_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-foundation/clock"
)

func TestClockFromFallsBackToTheRealClock(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	got := clock.ClockFrom(ctx).Now(ctx)

	assert.WithinDuration(t, time.Now(), got, time.Second,
		"a clock-less context must yield the real clock")
}

func TestClockFromReturnsTheAttachedClock(t *testing.T) {
	t.Parallel()

	anchor := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	ctx := clock.WithClock(t.Context(), clock.NewFixedClock(anchor))

	assert.Equal(t, anchor, clock.ClockFrom(ctx).Now(ctx))
}

func TestFixedClockNowIgnoresTheContext(t *testing.T) {
	t.Parallel()

	anchor := time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewFixedClock(anchor)
	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	assert.Equal(t, anchor, clk.Now(t.Context()))
	assert.Equal(t, anchor, clk.Now(canceled))
}

func TestSimulatedClockNowReturnsTheStart(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewSimulatedClock(start)
	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	assert.Equal(t, start, clk.Now(t.Context()))
	assert.Equal(t, start, clk.Now(canceled), "the context is ignored")
}

func TestSimulatedClockAdvanceReturnsAndKeepsTheNewTime(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewSimulatedClock(start)

	got := clk.Advance(90 * time.Minute)
	want := start.Add(90 * time.Minute)

	assert.Equal(t, want, got, "Advance must return the resulting time")
	assert.Equal(t, want, clk.Now(t.Context()), "Advance must persist the new time")
}

func TestSimulatedClockAdvanceIsMonotonic(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewSimulatedClock(start)

	prev := clk.Now(t.Context())
	for range 100 {
		got := clk.Advance(time.Second)
		assert.True(t, got.After(prev), "advancing by a positive duration must move strictly forward")
		prev = got
	}
}

func TestSimulatedClockSetRepositions(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewSimulatedClock(start)

	later := start.Add(24 * time.Hour)
	clk.Set(later)
	assert.Equal(t, later, clk.Now(ctx))

	// Set may move the clock backwards, unlike Advance by a positive duration.
	earlier := start.Add(-24 * time.Hour)
	clk.Set(earlier)
	assert.Equal(t, earlier, clk.Now(ctx))
}

func TestSimulatedClockWithClockReturnsTheSameInstance(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewSimulatedClock(start)
	ctx := clock.WithClock(t.Context(), clk)

	got, ok := clock.ClockFrom(ctx).(*clock.SimulatedClock)
	require.True(t, ok, "ClockFrom must return the attached *SimulatedClock")
	assert.Same(t, clk, got, "ClockFrom must return the same instance, not a copy")

	clk.Advance(time.Hour)
	assert.Equal(t, start.Add(time.Hour), clock.ClockFrom(ctx).Now(ctx),
		"advancing the original is seen through the context")
}

func TestSimulatedClockConcurrentAdvanceAndNow(t *testing.T) {
	t.Parallel()

	const workers = 50

	ctx := t.Context()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clk := clock.NewSimulatedClock(start)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() { clk.Advance(time.Millisecond) })
		wg.Go(func() { _ = clk.Now(ctx) })
	}
	wg.Wait()

	assert.Equal(t, start.Add(workers*time.Millisecond), clk.Now(ctx),
		"every concurrent Advance must be applied exactly once")
}
