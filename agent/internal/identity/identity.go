package identity

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type Identity struct {
	cert     *tls.Certificate
	certPath string
	keyPath  string
}

var ErrNotEnrolled = errors.New("The agent is not enrolled")

const keyPemFile string = "key.pem"
const certPemFile string = "cert.pem"

func Load(basePath string) (*Identity, error) {
	id := &Identity{}

	keyPath := filepath.Join(basePath, keyPemFile)
	certPath := filepath.Join(basePath, certPemFile)

	_, keyExistsErr := os.Stat(keyPath)
	_, certExistsErr := os.Stat(certPath)

	switch {
	case errors.Is(keyExistsErr, fs.ErrNotExist) || errors.Is(certExistsErr, fs.ErrNotExist):
		// if the files dont exist we still need to return the id because the other methods depend on it.
		return id, ErrNotEnrolled
	case keyExistsErr != nil || certExistsErr != nil:
		return nil, fmt.Errorf("incomplete identity in %s (key: %w, cert: %w)", basePath, keyExistsErr, certExistsErr)
	}

	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return id, fmt.Errorf("Bad data: %w", err)
	}

	// code runs outside main so this will not need mutex or similar
	id.cert = &cert

	return id, nil
}
