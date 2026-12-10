package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"log/slog"
	"math/big"
	"os"
	"path/filepath"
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

func TestBeginEnrollment(t *testing.T) {
	id := newTestIdentity(t)

	csrPEM, err := id.BeginEnrollment()
	if err != nil {
		t.Fatalf("BeginEnrollment() error = %v", err)
	}

	csrBlock, _ := pem.Decode(csrPEM)
	if csrBlock == nil {
		t.Fatal("BeginEnrollment() returned invalid CSR PEM")
	}
	csr, err := x509.ParseCertificateRequest(csrBlock.Bytes)
	if err != nil {
		t.Fatalf("ParseCertificateRequest() error = %v", err)
	}
	if err := csr.CheckSignature(); err != nil {
		t.Fatalf("CSR signature is invalid: %v", err)
	}

	keyPEM, err := os.ReadFile(id.pending())
	if err != nil {
		t.Fatalf("read pending key: %v", err)
	}
	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		t.Fatal("pending key is invalid PEM")
	}
	privateKey, err := x509.ParsePKCS8PrivateKey(keyBlock.Bytes)
	if err != nil {
		t.Fatalf("ParsePKCS8PrivateKey() error = %v", err)
	}
	key, ok := privateKey.(ed25519.PrivateKey)
	if !ok {
		t.Fatalf("pending key type = %T, want ed25519.PrivateKey", privateKey)
	}
	csrPublicKey, ok := csr.PublicKey.(ed25519.PublicKey)
	if !ok {
		t.Fatalf("CSR public key type = %T, want ed25519.PublicKey", csr.PublicKey)
	}
	if !csrPublicKey.Equal(key.Public()) {
		t.Fatal("CSR public key does not match pending private key")
	}
}

func TestCompleteEnrollment(t *testing.T) {
	t.Run("saves matching certificate and removes pending key", func(t *testing.T) {
		id := newTestIdentity(t)
		privateKey := newTestPrivateKey(t)
		keyPEM, certPEM := testCertificatePEM(t, privateKey, time.Now().Add(24*time.Hour))
		writePendingKey(t, id, keyPEM)

		if err := id.CompleteEnrollment(certPEM); err != nil {
			t.Fatalf("CompleteEnrollment() error = %v", err)
		}
		if id.cert.Load() == nil {
			t.Fatal("CompleteEnrollment() did not store certificate")
		}
		clientCert, err := id.GetClientCertificate(&tls.CertificateRequestInfo{
			SignatureSchemes: []tls.SignatureScheme{tls.Ed25519},
		})
		if err != nil {
			t.Fatalf("GetClientCertificate() after enrollment error = %v", err)
		}
		if clientCert == nil {
			t.Fatal("GetClientCertificate() returned nil after enrollment")
		}
		if _, err := os.Stat(id.identityPath); err != nil {
			t.Fatalf("identity file was not saved: %v", err)
		}
		if _, err := os.Stat(id.pending()); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("pending key still exists or stat failed: %v", err)
		}

		loaded, err := Load(filepath.Dir(id.identityPath))
		if err != nil {
			t.Fatalf("Load() after enrollment error = %v", err)
		}
		if loaded.cert.Load() == nil {
			t.Fatal("Load() did not load saved certificate")
		}
	})

	t.Run("rejects certificate signed for a different key without saving", func(t *testing.T) {
		id := newTestIdentity(t)
		pendingKeyPEM, _ := testCertificatePEM(t, newTestPrivateKey(t), time.Now().Add(24*time.Hour))
		_, otherCertPEM := testCertificatePEM(t, newTestPrivateKey(t), time.Now().Add(24*time.Hour))
		writePendingKey(t, id, pendingKeyPEM)

		if err := id.CompleteEnrollment(otherCertPEM); err == nil {
			t.Fatal("CompleteEnrollment() succeeded with a mismatched certificate key")
		}
		if id.cert.Load() != nil {
			t.Fatal("certificate was stored after failed enrollment")
		}
		if _, err := os.Stat(id.identityPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("identity file exists or stat failed after rejected enrollment: %v", err)
		}
		if _, err := os.Stat(id.pending()); err != nil {
			t.Fatalf("pending key should remain after rejected enrollment: %v", err)
		}
	})

	t.Run("rejects expired certificate without saving", func(t *testing.T) {
		id := newTestIdentity(t)
		keyPEM, certPEM := testCertificatePEM(t, newTestPrivateKey(t), time.Now().Add(-time.Hour))
		writePendingKey(t, id, keyPEM)

		if err := id.CompleteEnrollment(certPEM); err == nil {
			t.Fatal("CompleteEnrollment() succeeded with an expired certificate")
		}
		if id.cert.Load() != nil {
			t.Fatal("certificate was stored after failed enrollment")
		}
		if _, err := os.Stat(id.identityPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("identity file exists or stat failed after rejected enrollment: %v", err)
		}
	})
}

func TestRenewWithoutCertificate(t *testing.T) {
	id := newTestIdentity(t)
	if err := id.Renew(nil); err == nil {
		t.Fatal("Renew() succeeded without an enrolled certificate")
	}
}

func TestNeedsRenewal(t *testing.T) {
	testCases := []struct {
		name     string
		notAfter time.Time
		want     bool
	}{
		{name: "more than ten days remain", notAfter: time.Now().Add(30 * 24 * time.Hour), want: false},
		{name: "within ten days", notAfter: time.Now().Add(24 * time.Hour), want: true},
	}

	t.Run("without certificate", func(t *testing.T) {
		if !newTestIdentity(t).NeedsRenewal() {
			t.Fatal("NeedsRenewal() = false without a certificate, want true")
		}
	})

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			id := newTestIdentity(t)
			id.cert.Store(&tls.Certificate{Leaf: &x509.Certificate{NotAfter: tc.notAfter}})
			if got := id.NeedsRenewal(); got != tc.want {
				t.Fatalf("NeedsRenewal() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestGetClientCertificateWithoutEnrollment(t *testing.T) {
	id := newTestIdentity(t)
	certificate, err := id.GetClientCertificate(&tls.CertificateRequestInfo{})
	if err == nil {
		t.Fatal("GetClientCertificate() error = nil without an enrolled certificate")
	}
	if certificate != nil {
		t.Fatal("GetClientCertificate() returned a certificate before enrollment")
	}
}

func newTestIdentity(t *testing.T) *Identity {
	t.Helper()
	return &Identity{
		identityPath: filepath.Join(t.TempDir(), identityFile),
		log:          slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

func newTestPrivateKey(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey() error = %v", err)
	}
	return key
}

func testCertificatePEM(t *testing.T, key ed25519.PrivateKey, notAfter time.Time) ([]byte, PEM) {
	t.Helper()
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "kosmos test"},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	if err != nil {
		t.Fatalf("CreateCertificate() error = %v", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM, err := keyToPem(key)
	if err != nil {
		t.Fatalf("keyToPem() error = %v", err)
	}
	return keyPEM, PEM(certPEM)
}

func writePendingKey(t *testing.T, id *Identity, keyPEM []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(id.identityPath), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(id.pending(), keyPEM, permissions); err != nil {
		t.Fatalf("WriteFile() pending key error = %v", err)
	}
}
