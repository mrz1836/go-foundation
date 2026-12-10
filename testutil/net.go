package testutil

import (
	"testing"

	"github.com/mrz1836/go-foundation/testutil/nettest"
)

// FreeAddr reserves and releases an ephemeral loopback port and returns its
// address (host:port), so a test can bind a server to a port known to be free.
// The listener is closed before returning, so there is an inherent race window
// before the caller re-binds; it is a pragmatic helper for tests, not a
// guarantee.
//
// It calls nettest.FreeAddr, where the code lives; a test that needs no
// database helpers can import nettest, which imports only the standard library.
func FreeAddr(t testing.TB) string {
	t.Helper()
	return nettest.FreeAddr(t)
}
