package storage

import (
	"crypto/rand"
	"fmt"
	"time"
)

// GenerateID creates a unique, random ID prefixed by a domain.
func GenerateID(domain string) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp if entropy fails (rare)
		return fmt.Sprintf("%s_%d", domain, time.Now().UnixNano())
	}
	return fmt.Sprintf("%s_%x", domain, b)
}
