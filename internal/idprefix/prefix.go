// Package idprefix shares the TypeID prefix rules between generation and vet.
package idprefix

import "fmt"

// MaxLen is the maximum prefix length in bytes.
const MaxLen = 63

// Validate checks a prefix before generating or parsing an ID.
func Validate(prefix string) error {
	if prefix == "" {
		return nil
	}

	if len(prefix) > MaxLen {
		return fmt.Errorf("invalid prefix: %s, prefix length is %d, expected <= %d", prefix, len(prefix), MaxLen)
	}

	// Ensure that the prefix has only lowercase ASCII characters and underscores
	for _, c := range prefix {
		if c != '_' && (c < 'a' || c > 'z') {
			return fmt.Errorf("invalid prefix: '%s', prefix should match [a-z_]{0,%d}", prefix, MaxLen)
		}
	}

	return nil
}
