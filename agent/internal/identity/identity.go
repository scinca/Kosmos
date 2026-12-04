package identity

import (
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
		if errors.Is(err, fs.ErrNotExist) { // if the files dont exist, still return id because enrollment depends on it.
			return id, ErrNotEnrolled
		}
		return id, fmt.Errorf("Bad data: %w", err)
	}

	id.cert.Store(&certificate)
	return id, nil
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
