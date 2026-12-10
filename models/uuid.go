package models

import "github.com/mrz1836/go-foundation/ids"

// NewID returns a freshly minted UUID v7 string. v7 IDs embed a millisecond
// timestamp, so they sort lexicographically in creation order, and a list can
// be paginated by id alone instead of by a composite cursor.
//
// It calls ids.NewID, where the code lives. If the underlying RNG fails (a
// process-level fault, not a runtime condition on supported platforms), NewID
// panics.
func NewID() string {
	return ids.NewID()
}

// mintID returns id unchanged when it is already set, otherwise a freshly minted
// UUID v7. It centralizes the BeforeCreate contract shared by the model hooks:
// an explicitly-supplied ID is preserved so replay tooling can provide its own.
func mintID[ID ~string](id ID) ID {
	if id == "" {
		return ID(NewID())
	}

	return id
}
