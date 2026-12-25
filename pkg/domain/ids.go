package domain

import "github.com/google/uuid"

// idNamespace is a fixed UUIDv5 namespace for deterministic identifiers.
// It is not a secret, but it must never change: occurrence ids and replay
// idempotency keys depend on it.
var idNamespace = uuid.MustParse("6f0c2f7e-4d5a-4b3c-9e1f-0d5e7a8b9c01")

// NewID returns a UUIDv7 string (time-ordered, index friendly). crypto/rand
// failure is practically impossible; fall back to a random v4 instead of
// panicking a patient's app.
func NewID() string {
	if id, err := uuid.NewV7(); err == nil {
		return id.String()
	}
	return uuid.New().String()
}

// DeterministicID returns a stable UUIDv5 for key. Used for occurrence ids
// derived from the occurrence key.
func DeterministicID(key string) string {
	return uuid.NewSHA1(idNamespace, []byte(key)).String()
}

// OccurrenceUUID is DeterministicID scoped to occurrence keys so an
// occurrence id can never collide with another deterministic entity.
func OccurrenceUUID(key string) string {
	return DeterministicID("occurrence|" + key)
}
