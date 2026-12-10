package nettest_test

import (
	"net"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mrz1836/go-foundation/testutil/nettest"
)

// TestFreeAddrReturnsABindableLoopbackAddress proves FreeAddr returns a
// loopback host:port that a server can bind: the port was reserved and
// released, so binding it again succeeds.
//
// Another process can take a released port before the test binds it, the race
// FreeAddr documents; on a busy CI runner, parallel test packages open ports
// from the same range. So the test tries a few addresses and needs one of them
// to bind. A FreeAddr that kept its port would fail every attempt.
func TestFreeAddrReturnsABindableLoopbackAddress(t *testing.T) {
	t.Parallel()
	const attempts = 5

	var bindErr error
	for range attempts {
		addr := nettest.FreeAddr(t)

		host, port, err := net.SplitHostPort(addr)
		require.NoError(t, err)
		require.Equal(t, "127.0.0.1", host)
		require.NotEmpty(t, port)

		var lc net.ListenConfig
		ln, err := lc.Listen(t.Context(), "tcp", addr)
		if err != nil {
			bindErr = err
			continue
		}
		require.NoError(t, ln.Close())
		return
	}
	require.NoError(t, bindErr, "none of %d released addresses could be bound", attempts)
}
