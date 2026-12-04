package identity

import (
	"crypto/tls"
	"sync/atomic"
	"testing"
	"time"
)

func Test_NeedsRenewal(t *testing.T) {

	testCases := []struct {
		name     string
		expected bool
		identity *Identity
	}{
		{
			name:     "Happy path",
			expected: false,
			identity: createTestIdentity(t, time.Now().Add(20*24*time.Hour)),
		},
		{
			name:     "nil",
			expected: true,
			identity: &Identity{cert: atomic.Pointer[tls.Certificate]{}},
		},
		{
			name:     "expired",
			expected: true,
			identity: createTestIdentity(t, time.Now().Add(-5*time.Hour)),
		},
		{
			name:     "expires now",
			expected: true,
			identity: createTestIdentity(t, time.Now()),
		},
		{
			name:     "expires soon",
			expected: true,
			identity: createTestIdentity(t, time.Now().Add(5*24*time.Hour)),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			if got := tc.identity.NeedsRenewal(); got != tc.expected {
				t.Errorf("NeedsRenewal failed: expected: %t, got: %t", tc.expected, got)
			}
		})
	}
}
