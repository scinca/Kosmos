package ca

import (
	"crypto"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"fmt"
	"log/slog"
	"math/big"
	"time"
	"uuid"

	"github.com/scinca/Kosmos/server/internal/logger"
)

type CertificateAuthority struct {
	cert x509.Certificate
	key  crypto.Signer
	log  *slog.Logger
}

const lifeTime time.Duration = 45 * 24 * time.Hour
const clockSkew time.Duration = 5 * time.Minute

type CertProvider interface {
	Get() (x509.Certificate, crypto.Signer, error)
}

func Load(certProvider CertProvider) (*CertificateAuthority, error) {
	log := logger.NewModuleLogger("certificate authority")
	cert, key, err := certProvider.Get()
	if err != nil {
		return nil, fmt.Errorf("load key from provider")
	}

	return &CertificateAuthority{
		log:  log,
		key:  key,
		cert: cert,
	}, nil
}

func (ca *CertificateAuthority) newCsrTemplate(deviceId uuid.UUID, spki []byte) (*x509.Certificate, error) {
	// TODO: check for invalid csr.
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, fmt.Errorf("generate serial number")
	}

	serial.Add(serial, big.NewInt(1))
	expiry := time.Now().Add(lifeTime)

	if ca.cert.NotAfter.Before(expiry) {
		expiry = ca.cert.NotAfter
	}

	var info struct {
		Algorithm pkix.AlgorithmIdentifier
		PublicKey asn1.BitString
	}

	if _, err := asn1.Unmarshal(spki, &info); err != nil {
		return nil, err
	}

	ski := sha256.Sum256(info.PublicKey.Bytes)
	return &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: deviceId.String()},
		NotBefore:             time.Now().Add(-clockSkew),
		NotAfter:              expiry,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		Extensions:            []pkix.Extension{},
		BasicConstraintsValid: true,
		IsCA:                  false,
		SubjectKeyId:          ski[:20],
	}, nil
}

func (ca *CertificateAuthority) SignCSR(csrDER []byte, deviceId uuid.UUID) ([]byte, error) {
	csr, err := x509.ParseCertificateRequest(csrDER)
	if err != nil {
		return nil, fmt.Errorf("invalid csr: %w", err)
	}

	if err := csr.CheckSignature(); err != nil {
		return nil, fmt.Errorf("invalid signature: %w", err)
	}

	template, err := ca.newCsrTemplate(deviceId, csr.RawSubjectPublicKeyInfo)
	if err != nil {
		return nil, err
	}
	// serialnumber can be generated according to docs.
	der, err := x509.CreateCertificate(rand.Reader, template, &ca.cert, csr.PublicKey, ca.key)
	if err != nil {
		return nil, fmt.Errorf("create certificate: %w", err)
	}

	return der, nil
}
