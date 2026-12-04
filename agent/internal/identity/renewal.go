package identity

import (
	"crypto/tls"
	"fmt"
	"time"
)

// NeedsRenewal checks the leaf NotAfter field
func (i *Identity) NeedsRenewal() bool {
	expiration := time.Now().Add(10 * 24 * time.Hour)
	return i.cert.Leaf.NotAfter.After(expiration)
}

func (i *Identity) Renew(data CertPEM) error {
	keyPem, err := keyToPem(i.cert.PrivateKey)
	if err != nil {
		return err
	}

	certPem := []byte(data)

	certificate, err := tls.X509KeyPair(certPem, keyPem)
	if err != nil {
		return err
	}

	if err := i.saveBundle(keyPem, certPem); err != nil {
		return fmt.Errorf("error writing key: %w", err)
	}

	i.cert = &certificate
	return nil
}
