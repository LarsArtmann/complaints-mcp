package domaintest

import "testing"

// Must returns a function that unwraps a value and its error, or fails the
// test: Must[domain.Project](t)(domain.ParseProject("owner/repo")).
func Must[T any](t *testing.T) func(value T, err error) T {
	t.Helper()

	return func(value T, err error) T {
		t.Helper()

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		return value
	}
}
