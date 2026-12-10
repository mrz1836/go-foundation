package models_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-foundation/clock"
	"github.com/mrz1836/go-foundation/models"
)

// TestWithClockIsSharedWithTheClockPackage proves models and clock name one
// clock under one context key: a clock attached through either package is the
// one both ClockFrom functions return, so a test that fixes time through one
// moves it for code that reads it through the other.
func TestWithClockIsSharedWithTheClockPackage(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("a clock attached with models.WithClock is the one clock.ClockFrom returns", func(t *testing.T) {
		t.Parallel()
		clk := clock.NewSimulatedClock(start)
		ctx := models.WithClock(t.Context(), clk)

		got, ok := clock.ClockFrom(ctx).(*clock.SimulatedClock)
		require.True(t, ok, "clock.ClockFrom must return the clock models.WithClock attached")
		assert.Same(t, clk, got)

		clk.Advance(time.Hour)
		assert.Equal(t, start.Add(time.Hour), clock.ClockFrom(ctx).Now(ctx))
	})

	t.Run("a clock attached with clock.WithClock is the one models.ClockFrom returns", func(t *testing.T) {
		t.Parallel()
		clk := clock.NewSimulatedClock(start)
		ctx := clock.WithClock(t.Context(), clk)

		got, ok := models.ClockFrom(ctx).(*clock.SimulatedClock)
		require.True(t, ok, "models.ClockFrom must return the clock clock.WithClock attached")
		assert.Same(t, clk, got)

		clk.Advance(time.Hour)
		assert.Equal(t, start.Add(time.Hour), models.ClockFrom(ctx).Now(ctx))
	})

	t.Run("models.NewSimulatedClock makes a *clock.SimulatedClock", func(t *testing.T) {
		t.Parallel()
		ctx := models.WithClock(t.Context(), models.NewSimulatedClock(start))

		_, ok := models.ClockFrom(ctx).(*clock.SimulatedClock)
		assert.True(t, ok, "models.SimulatedClock must be the same type as clock.SimulatedClock")
	})

	t.Run("a clock.FixedClock is a models.Clock", func(t *testing.T) {
		t.Parallel()
		var clk models.Clock = clock.NewFixedClock(start)
		ctx := models.WithClock(t.Context(), clk)

		assert.Equal(t, start, clock.ClockFrom(ctx).Now(ctx))
	})
}
