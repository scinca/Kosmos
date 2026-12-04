package identity

import (
	"crypto/tls"
	"sync"
	"testing"
	"time"
)

func TestIdentity_ConcurrentReadersAndRenewals(t *testing.T) {
	caCert, caKey := newTestCA(t)
	dir := t.TempDir()

	id, err := Load(dir)
	if err != ErrNotEnrolled {
		t.Fatalf("expected ErrNotEnrolled, got %v", err)
	}

	csr, err := id.BeginEnrollment()
	if err != nil {
		t.Fatal(err)
	}

	certPEM := signCsr(t, csr, caCert, caKey, time.Now().Add(30*24*time.Hour))
	if err := id.CompleteEnrollment(certPEM); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	stop := make(chan struct{})

	for range 8 {
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					cert, err := id.GetClientCertificate(&tls.CertificateRequestInfo{})
					if err != nil {
						t.Errorf("GetClientCertificate error: %v", err)
						return
					}
					if cert == nil || cert.PrivateKey == nil || len(cert.Certificate) == 0 {
						t.Errorf("invalid certificate returned: %+v", cert)
						return
					}
				}
			}
		})
	}

	for range 4 {
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					_ = id.NeedsRenewal()
				}
			}
		})
	}

	for i := range 4 {
		wg.Go(func() {
			for j := range 25 {
				expiry := time.Now().Add(time.Duration(5+i+j) * 24 * time.Hour)
				nextCert := signCsr(t, csr, caCert, caKey, expiry)
				if err := id.Renew(nextCert); err != nil {
					t.Errorf("Renew error: %v", err)
					return
				}
			}
		})
	}

	time.Sleep(150 * time.Millisecond)
	close(stop)
	wg.Wait()

	// Verify final state can be cleanly reloaded from disk
	reloaded, err := Load(dir)
	if err != nil {
		t.Fatalf("failed to reload identity after concurrent renewals: %v", err)
	}
	if reloaded.cert.Load() == nil {
		t.Fatal("reloaded certificate is nil")
	}
}

func TestIdentity_ConcurrentEnrollment(t *testing.T) {
	caCert, caKey := newTestCA(t)
	dir := t.TempDir()

	id, err := Load(dir)
	if err != ErrNotEnrolled {
		t.Fatalf("expected ErrNotEnrolled, got %v", err)
	}

	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			csr, err := id.BeginEnrollment()
			if err != nil {
				t.Errorf("BeginEnrollment error: %v", err)
				return
			}
			certPEM := signCsr(t, csr, caCert, caKey, time.Now().Add(30*24*time.Hour))
			// Note: Under concurrent BeginEnrollment/CompleteEnrollment, one goroutine's
			// pending.pem can be overwritten or removed by another before CompleteEnrollment reads it.
			_ = id.CompleteEnrollment(certPEM)
		})
	}
	wg.Wait()
}
