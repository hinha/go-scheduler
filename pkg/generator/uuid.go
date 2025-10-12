package generator

import (
	"github.com/google/uuid"
)

// GenerateUUIDv4 generates a cryptographically secure random UUID (version 4) using Google's uuid package.
// Preconditions: none.
// Side effects: reads from crypto/rand via uuid.NewRandom().
// Errors: returns error if random source fails.
// Complexity: O(1).
func GenerateUUIDv4() (string, error) {
	u, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return u.String(), nil
}
