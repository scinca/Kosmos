package identity

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"time"
)

// GetClientCertificate is used by transport
func (i *Identity) GetClientCertificate(ri *tls.CertificateRequestInfo) (*tls.Certificate, error) {
	cert := i.cert.Load()
	if cert == nil {
		i.log.Error("certificate loading failed")
		return nil, errors.New("certificate was nil")
	}

	if err := ri.SupportsCertificate(cert); err != nil {
		i.log.Error("certificate is not supported", "error", err)
		return nil, err
	}

	return cert, nil
}

// validateLeaf checks if a leaf is valid before writing to disk.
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
