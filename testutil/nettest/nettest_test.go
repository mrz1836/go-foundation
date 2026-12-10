package nettest_test

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-foundation/testutil/nettest"
)

// TestFreeAddrReturnsABindableLoopbackAddress proves FreeAddr returns a
// loopback host:port that a server can bind: the port was reserved and
// released, so binding it again succeeds.
func TestFreeAddrReturnsABindableLoopbackAddress(t *testing.T) {
	t.Parallel()
	addr := nettest.FreeAddr(t)

	host, port, err := net.SplitHostPort(addr)
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1", host)
	assert.NotEmpty(t, port)

	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", addr)
	require.NoError(t, err, "the released address is free to bind")
	require.NoError(t, ln.Close())
}
