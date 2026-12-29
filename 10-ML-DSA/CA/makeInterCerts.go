package main

import (
	"crypto/mldsa"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"os"
	"time"
)

// Hierarchy:
//
//	Lab Root CA  ->  Lab Intermediate CA  ->  router-17, collector-1
//
// All files start with "ica-", so the block 10 files are not overwritten.

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func newKey() *mldsa.PrivateKey {
	key, err := mldsa.GenerateKey(mldsa.MLDSA65())
	check(err)
	return key
}

func main() {
	start := time.Now().Add(-time.Hour)

	// ---------------- 1. ROOT CA: signs itself ----------------
	rootKey := newKey()
	rootInfo := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Lab Root CA"},
		NotBefore:             start,
		NotAfter:              start.AddDate(1, 0, 0),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	rootCert, err := x509.CreateCertificate(rand.Reader, rootInfo, rootInfo, rootKey.PublicKey(), rootKey)
	check(err)

	// ---------------- 2. INTERMEDIATE CA: signed by the root ----------------
	icaKey := newKey()
	icaInfo := &x509.Certificate{
		SerialNumber:          big.NewInt(2),
		Subject:               pkix.Name{CommonName: "Lab Intermediate CA"},
		NotBefore:             start,
		NotAfter:              start.AddDate(0, 6, 0),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	icaCert, err := x509.CreateCertificate(rand.Reader, icaInfo, rootInfo, icaKey.PublicKey(), rootKey)
	check(err)

	// ---------------- 3. ROUTER: signed by the intermediate ----------------
	routerKey := newKey()
	routerInfo := &x509.Certificate{
		SerialNumber: big.NewInt(3),
		Subject:      pkix.Name{CommonName: "router-17"},
		DNSNames:     []string{"router-17"},
		NotBefore:    start,
		NotAfter:     start.AddDate(0, 3, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	routerCert, err := x509.CreateCertificate(rand.Reader, routerInfo, icaInfo, routerKey.PublicKey(), icaKey)
	check(err)

	// ---------------- 4. COLLECTOR: signed by the intermediate ----------------
	collectorKey := newKey()
	collectorInfo := &x509.Certificate{
		SerialNumber: big.NewInt(4),
		Subject:      pkix.Name{CommonName: "collector-1"},
		DNSNames:     []string{"collector-1"},
		NotBefore:    start,
		NotAfter:     start.AddDate(0, 3, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	collectorCert, err := x509.CreateCertificate(rand.Reader, collectorInfo, icaInfo, collectorKey.PublicKey(), icaKey)
	check(err)

	// ---------------- 5. HAND OUT ----------------
	// CA keys stay in CA/
	check(os.WriteFile("10-ML-DSA/CA/ica-root.key", rootKey.Bytes(), 0600))
	check(os.WriteFile("10-ML-DSA/CA/ica-intermediate.key", icaKey.Bytes(), 0600))

	// each side: the root to trust, the intermediate to send, its own certificate and key
	check(os.WriteFile("10-ML-DSA/Router/ica-root.crt", rootCert, 0644))
	check(os.WriteFile("10-ML-DSA/Router/ica-intermediate.crt", icaCert, 0644))
	check(os.WriteFile("10-ML-DSA/Router/ica-router.crt", routerCert, 0644))
	check(os.WriteFile("10-ML-DSA/Router/ica-router.key", routerKey.Bytes(), 0600))

	check(os.WriteFile("10-ML-DSA/Collector/ica-root.crt", rootCert, 0644))
	check(os.WriteFile("10-ML-DSA/Collector/ica-intermediate.crt", icaCert, 0644))
	check(os.WriteFile("10-ML-DSA/Collector/ica-collector.crt", collectorCert, 0644))
	check(os.WriteFile("10-ML-DSA/Collector/ica-collector.key", collectorKey.Bytes(), 0600))
}