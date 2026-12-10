package identity

import (
	"time"
)

// NeedsRenewal checks the leaf NotAfter field
func (i *Identity) NeedsRenewal() bool {
	expiration := time.Now().Add(10 * 24 * time.Hour)
	cert := i.cert.Load()
	return cert == nil || cert.Leaf.NotAfter.Before(expiration)
}

// Renew needs the fresh cert in pem format to persist it.
// It internally validates it and writes to disk
func (i *Identity) Renew(certPem PEM) error {
	i.log.Info("starting certificate renewal")
	keyPem, err := keyToPem(i.cert.Load().PrivateKey)
	if err != nil {
		return err
	}
	if err := i.saveBundle(keyPem, []byte(certPem)); err != nil {
		i.log.Error("saving bundle failed", "error", err)
		return err
	}
	return nil
}
