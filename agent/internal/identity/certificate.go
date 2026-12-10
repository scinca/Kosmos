package identity

import "crypto/tls"

// used by transport
func (i *Identity) GetClientCertificate(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
	return i.cert.Load(), nil // possibly add error handling back in.
}
