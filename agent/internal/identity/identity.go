package identity

import (
	"crypto/tls"
	"errors"
)

type Identity struct {
	cert *tls.Certificate
	dir  string // the directory to write to
}

var ErrNotEnrolled = errors.New("The agent is not enrolled")

const keyPemFile string = "key.pem"
const certPemFile string = "cert.pem"

func Load(basePath string) (*Identity, error) {
	id := &Identity{
		dir: basePath,
	}

	return id, nil
}
