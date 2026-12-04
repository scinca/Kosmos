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

	"github.com/google/renameio/v2"
)

/*
 * maybe consider atomic pointer if complete enrollment runs while other code does tls handshake
 * The GetClientCertificate method is the only one that tries to read the cert.
 */

// Identity is the central struct that holds the certificate and its filepath
type Identity struct {
	cert         *tls.Certificate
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

// pending creates the filepath for the pending file, so it isn't a permanent struct field.
func (i *Identity) pending() string {
	return filepath.Join(filepath.Dir(i.identityPath), pendingKeyFile)
}

// Load is the "constructor for identity.
// It creates a new identity and loads the certificate from disk
func Load(basePath string) (*Identity, error) {
	id := &Identity{
		identityPath: filepath.Join(basePath, identityFile),
	}

	certificate, err := tls.LoadX509KeyPair(id.identityPath, id.identityPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			// if the files dont exist we still need to return the id because BeginEnrollment depends on it.
			return id, ErrNotEnrolled
		}
		return id, fmt.Errorf("Bad data: %w", err)
	}

	id.cert = &certificate

	return id, nil
}

// BeginEnrollment starts teh enrollment process.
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

func keyToPem(key any) ([]byte, error) {
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), nil
}

// CompleteEnrollment needs the signed certificate in PEM format and saves it to disk.
// It internally also validates if it matches the pending key.
func (i *Identity) CompleteEnrollment(data CertPEM) error {
	keyPEM, err := os.ReadFile(i.pending())
	if err != nil {
		return err //context
	}

	certPEM := []byte(data)

	certificate, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return fmt.Errorf("Pending key does not match: %w", err)
	}

	if err := i.saveBundle(keyPEM, certPEM); err != nil {
		return fmt.Errorf("error writing key: %w", err)
	}

	_ = os.Remove(i.pending()) // cleanup, doesn't really matter if it fails since directory is root owned.

	i.cert = &certificate
	return nil
}

func (i *Identity) saveBundle(keyPem []byte, certPem []byte) error {
	bundle := slices.Concat(keyPem, certPem)
	return renameio.WriteFile(i.identityPath, bundle, permissions)

}
