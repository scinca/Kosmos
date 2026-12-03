package identity

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/google/renameio/v2"
)

type Identity struct {
	cert     *tls.Certificate
	certPath string
	keyPath  string
}

var ErrNotEnrolled = errors.New("The agent is not enrolled")

const keyPemFile string = "key.pem"
const certPemFile string = "cert.pem"

const pendingKeyFile string = "pending.pem"

func (i *Identity) pending() string {
	return filepath.Join(filepath.Dir(i.keyPath), pendingKeyFile)
}

func Load(basePath string) (*Identity, error) {
	id := &Identity{}

	keyPath := filepath.Join(basePath, keyPemFile)
	id.keyPath = keyPath

	certPath := filepath.Join(basePath, certPemFile)
	id.certPath = certPath

	_, keyExistsErr := os.Stat(keyPath)
	_, certExistsErr := os.Stat(certPath)

	switch {
	case errors.Is(keyExistsErr, fs.ErrNotExist) || errors.Is(certExistsErr, fs.ErrNotExist):
		// if the files dont exist we still need to return the id because the other methods depend on it.
		return id, ErrNotEnrolled
	case keyExistsErr != nil || certExistsErr != nil:
		return nil, fmt.Errorf("incomplete identity in %s: %w", basePath, errors.Join(keyExistsErr, certExistsErr))
	}

	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return id, fmt.Errorf("Bad data: %w", err)
	}

	// code runs outside main loop so this will not need mutex or similar
	id.cert = &cert

	return id, nil
}

func (i *Identity) BeginEnrollment() ([]byte, error) {
	if err := os.MkdirAll(filepath.Dir(i.keyPath), 0o700); err != nil {
		return nil, fmt.Errorf("error creating base directory: %w", err)
	}

	// TODO: Check whether p256 and ecdsa are the best after anthropic or cloudflare statement (mostlikely).
	// Also determine whether the infrastructure support is there.
	key, err := ecdsa.GenerateKey(elliptic.P256(), nil) // io reader is ignored anyways.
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

	renameio.WriteFile(i.pending(), keyPEM, 0o600)

	csrPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE SIGNING REQUEST", Bytes: csrDER})
	return csrPEM, nil
}

func keyToPem(key *ecdsa.PrivateKey) ([]byte, error) {
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}

	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	return keyPEM, nil
}

func (i *Identity) CompleteEnrollment(certData []byte) error {
	keyPEM, err := os.ReadFile(i.pending())
	if err != nil {
		return err //context
	}

	certificate, err := tls.X509KeyPair(certData, keyPEM)
	if err != nil {
		return fmt.Errorf("Pending key does not match: %w", err)
	}

	if err := os.Rename(i.pending(), i.keyPath); err != nil {
		return fmt.Errorf("error writing key: %w", err)
	}

	i.cert = &certificate
	return nil
}
