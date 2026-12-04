package identity

import (
	"crypto/tls"
)

func (i *Identity) GetClientCertificate(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
	return i.cert.Load(), nil // possibly add error handling back in.
}
