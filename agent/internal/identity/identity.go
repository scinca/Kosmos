package identity

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"

	"github.com/google/renameio/v2"
	"github.com/scinca/Kosmos/internal/logger"
)

// Identity is the central struct that holds the certificate and its filepath
type Identity struct {
	cert         atomic.Pointer[tls.Certificate]
	identityPath string
	log          *slog.Logger
}

// PEM is a strong type used to avoid confusion between formats.
type PEM []byte

var ErrNotEnrolled = errors.New("The agent is not enrolled")

const identityFile string = "identity.pem"
const pendingKeyFile string = "pending.pem"
const permissions os.FileMode = 0o600
const clockSkew = 5 * time.Minute // can probably be tighter window.

// pending builds the filepath for the pending file.
func (i *Identity) pending() string {
	return filepath.Join(filepath.Dir(i.identityPath), pendingKeyFile)
}

// Load is the "constructor" for identity.
// It creates a new identity and loads the certificate from disk.
// If the error is that the app wasn't enrolled it still returns a valid identity so that the application can begin enrollment.
// On any other error the *Identity will be nil. This is an irrecoverable error.
func Load(basePath string) (*Identity, error) {
	id := &Identity{
		identityPath: filepath.Join(basePath, identityFile),
		log:          logger.NewModuleLogger("identity"),
	}

	certificate, err := tls.LoadX509KeyPair(id.identityPath, id.identityPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) { // if the files dont exist, still return id because enrollment depends on it.
			return id, ErrNotEnrolled
		}
		return nil, fmt.Errorf("Bad data: %w", err)
	}

	id.cert.Store(&certificate)
	return id, nil
}

// BeginEnrollment starts the enrollment process.
// It creates a new private key and returns a certificate signing request.
func (i *Identity) BeginEnrollment() (PEM, error) {
	i.log.Info("begin enrollment")
	if err := os.MkdirAll(filepath.Dir(i.identityPath), 0o700); err != nil {
		return nil, fmt.Errorf("error creating base directory: %w", err)
	}

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to generate key: %w", err)
	}

	csrDER, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, key)
	if err != nil {
		return nil, fmt.Errorf("Failed to create CSR: %w", err)
	}

	keyPEM, err := keyToPem(key)
	if err != nil || keyPEM == nil {
		return nil, fmt.Errorf("bad key: %w", err)
	}

	if err := renameio.WriteFile(i.pending(), keyPEM, permissions); err != nil {
		return nil, err
	}

	return PEM(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE SIGNING REQUEST", Bytes: csrDER})), nil
}

// CompleteEnrollment needs the signed certificate in PEM format and saves it to disk.
// It internally also validates if it matches the pending key.
func (i *Identity) CompleteEnrollment(certPem PEM) error {
	keyPEM, err := os.ReadFile(i.pending())
	if err != nil {
		return fmt.Errorf("could not read file with pending key: %w", err)
	}

	if err := i.saveBundle(keyPEM, []byte(certPem)); err != nil {
		return err
	}

	// It doesn't really matter if os.Remove fails
	// since the pending file is in a root owned directory with 0o600 permissions.
	// Handle error anyways so linter doesn't complain.
	if err := os.Remove(i.pending()); err != nil {
		i.log.Info("error removing the pending file after successful enrollment.", "error", err)
	}

	i.log.Info("enrollment complete")
	return nil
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

	if err := validateLeaf(certificate.Leaf, time.Now()); err != nil {
		return fmt.Errorf("certificate rejected: %w", err)
	}

	if err := renameio.WriteFile(i.identityPath, slices.Concat(keyPem, certPem), permissions); err != nil {
		return fmt.Errorf("error writing identity to disk: %w", err)
	}

	i.cert.Store(&certificate)
	i.log.Info("saved identity", "path", i.identityPath)

	return nil
}

func keyToPem(key crypto.PrivateKey) ([]byte, error) {
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), nil
}

func validateLeaf(leaf *x509.Certificate, now time.Time) error {
	if leaf == nil {
		return fmt.Errorf("certificate was nil")
	}

	if now.Add(clockSkew).Before(leaf.NotBefore) {
		return fmt.Errorf("certificate not valid until %s", leaf.NotBefore)
	}

	if now.After(leaf.NotAfter) {
		return fmt.Errorf("certificate expired at %s", leaf.NotAfter)
	}

	return nil
}
