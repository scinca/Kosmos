package transport

import (
	"crypto/tls"
	"net/http"
	"time"

	"github.com/scinca/Kosmos/agent/internal/identity"
)

const defaultTimeout = 10 * time.Second

type ApiClient struct {
	baseUrl string
	client  *http.Client
}

func New(id *identity.Identity, baseUrl string) *ApiClient {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion:           tls.VersionTLS13,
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
