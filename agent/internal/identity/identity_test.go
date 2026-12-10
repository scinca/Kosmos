package identity

import (
	"crypto/x509"
	"errors"
	"testing"
	"time"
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

func TestValidateLeaf(t *testing.T) {
	now := time.Date(2025, time.January, 15, 12, 0, 0, 0, time.UTC)

	testCases := []struct {
		name      string
		notBefore time.Time
		notAfter  time.Time
		wantErr   bool
	}{
		{
			name:      "currently valid",
			notBefore: now.Add(-time.Hour),
			notAfter:  now.Add(time.Hour),
		},
		{
			name:      "not before within clock skew",
			notBefore: now.Add(clockSkew),
			notAfter:  now.Add(time.Hour),
		},
		{
			name:      "not before beyond clock skew",
			notBefore: now.Add(clockSkew + time.Nanosecond),
			notAfter:  now.Add(time.Hour),
			wantErr:   true,
		},
		{
			name:      "expired",
			notBefore: now.Add(-time.Hour),
			notAfter:  now.Add(-time.Nanosecond),
			wantErr:   true,
		},
	}

	if err := validateLeaf(nil, now.Add(time.Hour)); err == nil {
		t.Fatalf("validateLeaf should have failed with a nil certificate")
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			leaf := &x509.Certificate{
				NotBefore: tc.notBefore,
				NotAfter:  tc.notAfter,
			}

			err := validateLeaf(leaf, now)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateLeaf() error = %v, wantErr %t", err, tc.wantErr)
			}
		})
	}
}
