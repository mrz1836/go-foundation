package testutil_test

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-foundation/testutil"
	"github.com/mrz1836/go-foundation/testutil/httpfake"
	"github.com/mrz1836/go-foundation/testutil/logtest"
)

// TestHelpersAreTheDependencyFreePackagesTypes proves testutil's HTTP doer
// double and log recorder are the httpfake and logtest types themselves, not
// copies: a value of one passes wherever the other is wanted.
func TestHelpersAreTheDependencyFreePackagesTypes(t *testing.T) {
	t.Parallel()

	t.Run("testutil.NewFakeHTTPDoer makes a *httpfake.FakeHTTPDoer", func(t *testing.T) {
		t.Parallel()
		calls := func(f *httpfake.FakeHTTPDoer) int { return f.Calls() }

		assert.IsType(t, &httpfake.FakeHTTPDoer{}, testutil.NewFakeHTTPDoer())
		assert.Zero(t, calls(testutil.NewFakeHTTPDoer()))
	})

	t.Run("a testutil.RecordingHandler is a logtest.RecordingHandler, and back", func(t *testing.T) {
		t.Parallel()
		records := func(h *testutil.RecordingHandler) []map[string]any { return h.Records() }
		rec := &logtest.RecordingHandler{}
		slog.New(rec).Info("seen through either name")

		assert.IsType(t, &logtest.RecordingHandler{}, &testutil.RecordingHandler{})
		got := records(rec)
		require.Len(t, got, 1)
		assert.Equal(t, "seen through either name", got[0]["msg"])
	})
}
