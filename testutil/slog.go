package testutil

import "github.com/mrz1836/go-foundation/testutil/logtest"

// RecordingHandler captures the structured attributes of every log record, so a
// test can assert on the log's cadence and content rather than on its absence.
// Each record is a map with "msg" and "level" keys plus one key per attribute.
//
// It is the same type as logtest.RecordingHandler, where the code lives; a test
// that needs no database helpers can import logtest, which imports only the
// standard library.
type RecordingHandler = logtest.RecordingHandler
