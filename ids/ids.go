// Package ids mints UUID v7 identifiers, which sort in creation order.
//
// A UUID v7 embeds a millisecond timestamp ahead of its random bits, so ids
// compare lexicographically in the order they were minted, and a list can be
// paginated by id alone instead of by a composite cursor.
//
// models.NewID calls NewID, so ids minted through either package are the same
// kind. The package imports only the standard library and
// github.com/google/uuid, so a library can mint ids without linking an ORM or a
// database driver.
package ids

import "github.com/google/uuid"

// NewID returns a freshly minted UUID v7 string. A v7 id embeds a millisecond
// timestamp, so ids sort lexicographically in creation order.
//
// If the underlying RNG fails (a process-level fault, not a runtime condition
// on supported platforms), NewID panics with a message that starts with "ids:".
func NewID() string {
	id, err := uuid.NewV7()
	if err != nil {
		panic("ids: UUID v7 generation failed: " + err.Error())
	}

	return id.String()
}
