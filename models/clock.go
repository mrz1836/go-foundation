package models

import (
	"context"
	"time"

	"github.com/mrz1836/go-foundation/clock"
)

// Clock abstracts "now" so callers can be given deterministic time. It is the
// same type as clock.Clock, where the code lives.
type Clock = clock.Clock

// FixedClock is a Clock that always returns a constant time, regardless of the
// context or the wall clock. It is the same type as clock.FixedClock.
type FixedClock = clock.FixedClock

// SimulatedClock is a Clock whose current time can be advanced or repositioned
// by the caller, for deterministic tests of time-dependent behavior. It is the
// same type as clock.SimulatedClock, which documents it in full.
type SimulatedClock = clock.SimulatedClock

// NewFixedClock returns a FixedClock anchored at t. It calls
// clock.NewFixedClock.
func NewFixedClock(t time.Time) FixedClock {
	return clock.NewFixedClock(t)
}

// NewSimulatedClock returns a SimulatedClock whose current time starts at t.
// It calls clock.NewSimulatedClock.
func NewSimulatedClock(t time.Time) *SimulatedClock {
	return clock.NewSimulatedClock(t)
}

// WithClock returns a child context carrying clk. It calls clock.WithClock, so
// both packages use one context key: a clock attached with either WithClock is
// the one both ClockFrom functions return.
func WithClock(ctx context.Context, clk Clock) context.Context {
	return clock.WithClock(ctx, clk)
}

// ClockFrom returns the Clock attached to ctx, or a real-time default clock
// when none is attached. It calls clock.ClockFrom, so it also returns a clock
// attached with clock.WithClock.
func ClockFrom(ctx context.Context) Clock {
	return clock.ClockFrom(ctx)
}
