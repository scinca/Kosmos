package transport

import (
	"crypto/tls"
	"net/http"
	"time"

	"github.com/scinca/Kosmos/internal/identity"
)

const defaultTimeout = 10 * time.Second

type ApiClient struct {
	baseUrl string
	client  *http.Client
}

func New(id *identity.Identity, baseUrl string) *ApiClient {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion:           tls.VersionTLS12,
			GetClientCertificate: id.GetClientCertificate,
		},
		ForceAttemptHTTP2:   true,
		TLSHandshakeTimeout: defaultTimeout,
	}

	return &ApiClient{
		baseUrl: baseUrl,
		client: &http.Client{
			Transport: tr,
			Timeout:   defaultTimeout,
		},
	}

}

// TODOS:
// Actual enrollment flow, getting the enrollment token...

func SendCSR(csr identity.CsrPEM, token string) (identity.CertPEM, error) {

	return nil, nil
}
