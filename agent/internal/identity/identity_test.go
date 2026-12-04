package identity

import (
	"errors"
	"path/filepath"
	"testing"
)

type testCase struct {
	name          string
	wantErr       bool
	directoryPath string
}

// TestLoadEmptyDir should return an needs renewal error.
func TestLoadEmptyDir(t *testing.T) {
	tc := testCase{
		name:          "Load Empty directory should return error.",
		wantErr:       true,
		directoryPath: "",
	}

	dir := t.TempDir()
	path := filepath.Join(dir, tc.directoryPath)

	_, err := Load(path)
	got := err != nil
	if tc.wantErr != got {
		t.Errorf("Case %s: got: %t, want: %t", tc.name, got, tc.wantErr)
	}

	if !errors.Is(err, ErrNotEnrolled) {
		t.Errorf("Case %s: returned the wrong error: got: %v", tc.name, err)
	}
}
