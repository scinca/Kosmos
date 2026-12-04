package identity

import (
	"time"
)

// NeedsRenewal checks the leaf NotAfter field
func (i *Identity) NeedsRenewal() bool {
	expiration := time.Now().Add(10 * 24 * time.Hour)
	return i.cert.Leaf.NotAfter.After(expiration)
}

func (i *Identity) Renew(certPem CertPEM) error {
	keyPem, err := keyToPem(i.cert.PrivateKey)
	if err != nil {
		return err
	}

	return i.saveBundle(keyPem, []byte(certPem))
}
