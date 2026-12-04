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
	"slices"
	"sync/atomic"

	"github.com/google/renameio/v2"
)

// Identity is the central struct that holds the certificate and its filepath
type Identity struct {
	cert         atomic.Pointer[tls.Certificate]
	identityPath string
}

// CsrPEM is used to avoid confusion between formats.
type CsrPEM []byte

// CertPEM is used to avoid confusion between formats.
type CertPEM []byte

var ErrNotEnrolled = errors.New("The agent is not enrolled")

const identityFile string = "identity.pem"
const pendingKeyFile string = "pending.pem"
const permissions os.FileMode = 0o600

// pending builds the filepath for the pending file.
func (i *Identity) pending() string {
	return filepath.Join(filepath.Dir(i.identityPath), pendingKeyFile)
}

// Load is the "constructor" for identity.
// It creates a new identity and loads the certificate from disk
func Load(basePath string) (*Identity, error) {
	id := &Identity{
		identityPath: filepath.Join(basePath, identityFile),
	}

	certificate, err := tls.LoadX509KeyPair(id.identityPath, id.identityPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) { // if the files dont exist, still return id because enrollment depends on it.
			return id, ErrNotEnrolled
		}
		return id, fmt.Errorf("Bad data: %w", err)
	}

	id.cert.Store(&certificate)
	return id, nil
}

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
		return nil, fmt.Errorf("bad key: %w", err)
	}

	if err := renameio.WriteFile(i.pending(), keyPEM, permissions); err != nil {
		return nil, err
	}

	return CsrPEM(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE SIGNING REQUEST", Bytes: csrDER})), nil
}

// CompleteEnrollment needs the signed certificate in PEM format and saves it to disk.
// It internally also validates if it matches the pending key.
func (i *Identity) CompleteEnrollment(certPem CertPEM) error {
	keyPEM, err := os.ReadFile(i.pending())
	if err != nil {
		return fmt.Errorf("could not read file with pending key: %w", err)
	}

	defer os.Remove(i.pending())
	return i.saveBundle(keyPEM, []byte(certPem))
}

// used by transport
func (i *Identity) GetClientCertificate(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
	return i.cert.Load(), nil // possibly add error handling back in.
}

func (i *Identity) saveBundle(keyPem []byte, certPem []byte) error {
	certificate, err := tls.X509KeyPair(certPem, keyPem)
	if err != nil {
		return fmt.Errorf("Pending key does not match: %w", err)
	}

	if err := renameio.WriteFile(i.identityPath, slices.Concat(keyPem, certPem), permissions); err != nil {
		return fmt.Errorf("error writing key: %w", err)
	}

	i.cert.Store(&certificate)
	return nil
}

func keyToPem(key any) ([]byte, error) {
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), nil
}
