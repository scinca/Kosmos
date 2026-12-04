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

type Identity struct { // maybe consider atomic pointer if complete enrollment runs while other code does tls handshake (also the getclientcertificate needs to be implemented)
	cert         *tls.Certificate
	identityPath string
}

type CsrPEM []byte
type KeyPEM []byte
type CertPEM []byte

var ErrNotEnrolled = errors.New("The agent is not enrolled")

const identityFile string = "identity.pem"

const pendingKeyFile string = "pending.pem"

// pending creates the filepath for the pending file, so it isn't a permanent struct field.
func (i *Identity) pending() string {
	return filepath.Join(filepath.Dir(i.identityPath), pendingKeyFile)
}

func Load(basePath string) (*Identity, error) {
	id := &Identity{
		identityPath: filepath.Join(basePath, identityFile),
	}

	cert, err := tls.LoadX509KeyPair(id.identityPath, id.identityPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			// if the files dont exist we still need to return the id because BeginEnrollment depends on it.
			return id, ErrNotEnrolled
		}
		return id, fmt.Errorf("Bad data: %w", err)
	}

	// code runs outside main loop so this will not need mutex or similar
	id.cert = &cert

	return id, nil
}

func (i *Identity) BeginEnrollment() (CsrPEM, error) {
	if err := os.MkdirAll(filepath.Dir(i.identityPath), 0o700); err != nil {
		return nil, fmt.Errorf("error creating base directory: %w", err)
	}

	// determine whether the infrastructure support is there for ed25519.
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

	if err := renameio.WriteFile(i.pending(), []byte(keyPEM), 0o600); err != nil {
		return nil, err
	}

	csrPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE SIGNING REQUEST", Bytes: csrDER})
	return CsrPEM(csrPEM), nil
}

func keyToPem(key *ecdsa.PrivateKey) (KeyPEM, error) {
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}

	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	return KeyPEM(keyPEM), nil
}

func (i *Identity) CompleteEnrollment(certData CertPEM) error {
	keyPEM, err := os.ReadFile(i.pending())
	if err != nil {
		return err //context
	}

	certPEM := []byte(certData) // cast back once.

	certificate, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return fmt.Errorf("Pending key does not match: %w", err)
	}

	bundle := slices.Concat(keyPEM, certPEM)

	if err := renameio.WriteFile(i.identityPath, bundle, 0o600); err != nil {
		return fmt.Errorf("error writing key: %w", err)
	}

	_ = os.Remove(i.pending()) // cleanup, doesn't really matter if it fails since directory is root owned.

	i.cert = &certificate
	return nil
}
