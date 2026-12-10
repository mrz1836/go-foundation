package ids_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-foundation/ids"
)

// errRNGFailure simulates a process-level RNG fault.
var errRNGFailure = errors.New("rng failure")

// failingReader fails every read, standing in for a broken RNG.
type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errRNGFailure
}

func TestNewIDReturnsAUUIDv7(t *testing.T) {
	t.Parallel()

	id := ids.NewID()
	require.NotEmpty(t, id)

	parsed, err := uuid.Parse(id)
	require.NoError(t, err)
	assert.Equal(t, uuid.Version(7), parsed.Version())
}

func TestNewIDSortsInCreationOrder(t *testing.T) {
	t.Parallel()

	const n = 1000

	minted := make([]string, n)
	for i := range minted {
		minted[i] = ids.NewID()
	}

	for i := 1; i < n; i++ {
		assert.LessOrEqual(t, minted[i-1], minted[i],
			"v7 ids must sort non-decreasingly in creation order")
	}
}

func TestNewIDPanicsOnRNGFailure(t *testing.T) {
	// Not parallel: replaces the UUID package's global random source.
	uuid.SetRand(failingReader{})
	t.Cleanup(func() { uuid.SetRand(nil) })

	assert.PanicsWithValue(t, "ids: UUID v7 generation failed: "+errRNGFailure.Error(),
		func() { _ = ids.NewID() })
}
