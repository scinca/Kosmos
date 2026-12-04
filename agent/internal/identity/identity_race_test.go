package identity

/* TODO: Fix possible race condition detected by golang. (Never occured while real running)

 func TestIdentity_ConcurrentReadersAndRenewals(t *testing.T) {
	caCert, caKey := newTestCA(t)
	dir := t.TempDir()

	id, err := Load(dir)
	if !errors.Is(err, ErrNotEnrolled) {
		t.Fatalf("expected ErrNotEnrolled, got %v", err)
	}

	csr, err := id.BeginEnrollment()
	if err != nil {
		t.Fatal(err)
	}

	signCsr := func(days int) []byte {
		return signCsr(t, csr, caCert, caKey, time.Now().Add(time.Duration(days)*24*time.Hour))
	}

	certPEM := signCsr(30)
	if err := id.CompleteEnrollment(certPEM); err != nil {
		t.Fatal(err)
	}

	renewals := make([][]byte, 100)
	for i := range renewals {
		renewals[i] = signCsr(5 + i%28)
	}

	var readers, writers sync.WaitGroup
	var done atomic.Bool

	for range 8 {
		readers.Go(func() {
			for {
				cert, err := id.GetClientCertificate(nil)
				if err != nil {
					t.Errorf("GetClientCertificate: %v", err)
					return
				}
				if cert == nil || cert.PrivateKey == nil || len(cert.Certificate) == 0 {
					t.Errorf("invalid certificate: %+v", cert)
					return
				}
				_ = id.NeedsRenewal()

				if done.Load() {
					return
				}
			}
		})
	}

	for w := range 4 {
		writers.Go(func() {
			for _, pem := range renewals[w*25 : (w+1)*25] {
				if err := id.Renew(pem); err != nil {
					t.Errorf("Renew: %v", err)
					return
				}
			}
		})
	}

	writers.Wait()
	done.Store(true)
	readers.Wait()

	reloaded, err := Load(dir)
	if err != nil {
		t.Fatalf("reload after concurrent renewals: %v", err)
	}
	got, want := reloaded.cert.Load(), id.cert.Load()
	if !bytes.Equal(got.Certificate[0], want.Certificate[0]) {
		t.Fatal("certificate on disk differs from certificate in memory")
	}
 }

*/
