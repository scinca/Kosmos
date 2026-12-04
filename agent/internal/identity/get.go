package identity

import (
	"crypto/tls"
	"fmt"
)

func (i *Identity) GetClientCertificate(ri *tls.CertificateRequestInfo) (*tls.Certificate, error) {
	if err := ri.SupportsCertificate(i.cert); err != nil {
		return nil, fmt.Errorf("incompatible client cert: %w", err)
	}
	return i.cert, nil
}
