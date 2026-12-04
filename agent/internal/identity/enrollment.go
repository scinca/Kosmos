package identity

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/renameio/v2"
)

// BeginEnrollment starts the enrollment process.
// It creates a new private key and returns a certificate signing request.
func (i *Identity) BeginEnrollment() (CsrPEM, error) {
	if err := os.MkdirAll(filepath.Dir(i.identityPath), 0o700); err != nil {
		return nil, fmt.Errorf("error creating base directory: %w", err)
	}

	// determine whether the infrastructure support is there for ed25519.
	key, err := ecdsa.GenerateKey(elliptic.P256(), nil)
	if err != nil {
		return nil, fmt.Errorf("Failed to generate key: %w", err)
	}

	csrDER, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, key)
	if err != nil {
		return nil, fmt.Errorf("Failed to create CSR: %w", err)
	}

	keyPEM, err := keyToPem(key)
	if err != nil {
		return nil, err // context
	}

	if err := renameio.WriteFile(i.pending(), keyPEM, permissions); err != nil {
		return nil, err
	}

	csrPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE SIGNING REQUEST", Bytes: csrDER})
	return CsrPEM(csrPEM), nil
}

// CompleteEnrollment needs the signed certificate in PEM format and saves it to disk.
// It internally also validates if it matches the pending key.
func (i *Identity) CompleteEnrollment(certPem CertPEM) error {
	keyPEM, err := os.ReadFile(i.pending())
	if err != nil {
		return err //context
	}

	defer os.Remove(i.pending())
	return i.saveBundle(keyPEM, []byte(certPem))
}
