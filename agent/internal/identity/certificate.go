package identity

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"time"
)

// used by transport
func (i *Identity) GetClientCertificate(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
	return i.cert.Load(), nil // possibly add error handling back in.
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
