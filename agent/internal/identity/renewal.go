package identity

import (
	"errors"
	"time"
)

// NeedsRenewal checks the leaf NotAfter field
func (i *Identity) NeedsRenewal() bool {
	expiration := time.Now().Add(10 * 24 * time.Hour)
	cert := i.cert.Load()
	return cert == nil || cert.Leaf.NotAfter.Before(expiration)
}

// Renew needs the fresh cert in pem format to persist it.
// The cert needs to be in DER format.
// It internally validates it and writes to disk
func (i *Identity) Renew(certDer []byte) error {
	i.log.Info("starting certificate renewal")

	cert := i.cert.Load()
	if cert == nil {
		return errors.New("certificate is nil")
	}

	keyPem, err := keyToPem(cert.PrivateKey)
	if err != nil {
		return err
	}
	if err := i.saveBundle(keyPem, certDer); err != nil {
		i.log.Error("saving bundle failed", "error", err)
		return err
	}
	return nil
}
