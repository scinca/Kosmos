package identity

import (
	"errors"
	"testing"
)

// TestLoadEmptyDir should return an needs renewal error.
func TestLoadEmptyDir(t *testing.T) {
	_, err := Load(t.TempDir())

	if err == nil {
		t.Fatalf("Load Empty directory should return error: got: %v, want: %v", err, ErrNotEnrolled)
	}

	if !errors.Is(err, ErrNotEnrolled) {
		t.Errorf("returned the wrong error: got: %v", err)
	}
}
