package testutil

import "github.com/mrz1836/go-foundation/testutil/httpfake"

// FakeHTTPDoer is a programmable HTTP test double. It is the same type as
// httpfake.FakeHTTPDoer, where the code lives; a test that needs no database
// helpers can import httpfake, which imports only the standard library.
type FakeHTTPDoer = httpfake.FakeHTTPDoer

// NewFakeHTTPDoer returns an empty FakeHTTPDoer. Unstubbed requests get a
// 200 OK with an empty body unless StubDefault overrides the fallback. It calls
// httpfake.NewFakeHTTPDoer.
func NewFakeHTTPDoer() *FakeHTTPDoer {
	return httpfake.NewFakeHTTPDoer()
}
