package telemetry

import "github.com/google/uuid"

// mustUUID parses a fixture UUID literal. Extracted from the removed
// isolated-fixture integration test, which was the only other user.
func mustUUID(s string) uuid.UUID { return uuid.MustParse(s) }
