package assert

import (
	"strings"
	"testing"
)

func Equal[T comparable](t *testing.T, actual, expected T) {
	t.Helper()

	if actual != expected {
		t.Errorf("got %v; want: %v", actual, expected)
	}
}

func StringContains(t *testing.T, actual, expectedSubstring string) {
	t.Helper()

	if !strings.Contains(actual, expectedSubstring) {
		t.Errorf("got: %v; expected to contain: %v", actual, expectedSubstring)
	}
}

func NilError(t *testing.T, actual error) {
	t.Helper()

	if actual != nil {
		t.Errorf("got: %v; expected: nil", actual)
	}
}

func WantErr(t *testing.T, actual error, expected bool) {
	t.Helper()

	if !expected && actual != nil {
		t.Errorf("got: %v; expected: nil", actual)
	} else if expected && actual == nil {
		t.Errorf("got: %v; expected: error", actual)
	}
}
