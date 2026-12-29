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

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	// ---------------- 1. ROOT CA: signs itself ----------------
	rootKey, err := mldsa.GenerateKey(mldsa.MLDSA65())
	check(err)
	rootInfo := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Lab Root CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(1, 0, 0),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	rootCert, err := x509.CreateCertificate(rand.Reader, rootInfo, rootInfo, rootKey.PublicKey(), rootKey)
	check(err)

	// ---------------- 2. ROUTER: "this key belongs to router-17", signed by the root ----------------
	routerKey, err := mldsa.GenerateKey(mldsa.MLDSA65())
	check(err)
	routerInfo := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "router-17"},
		DNSNames:     []string{"router-17"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(0, 3, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	routerCert, err := x509.CreateCertificate(rand.Reader, routerInfo, rootInfo, routerKey.PublicKey(), rootKey)
	check(err)

	// ---------------- 2b. COLLECTOR: its own certificate, from the same root (block 08) ----------------
	collectorKey, err := mldsa.GenerateKey(mldsa.MLDSA65())
	check(err)
	collectorInfo := &x509.Certificate{
		SerialNumber: big.NewInt(3),
		Subject:      pkix.Name{CommonName: "collector-1"},
		DNSNames:     []string{"collector-1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(0, 3, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	collectorCert, err := x509.CreateCertificate(rand.Reader, collectorInfo, rootInfo, collectorKey.PublicKey(), rootKey)
	check(err)

	// ---------------- 3. HAND OUT: each machine gets only what it needs ----------------
	check(os.WriteFile("10-ML-DSA/CA/root.key", rootKey.Bytes(), 0600))
	check(os.WriteFile("10-ML-DSA/Collector/root.crt", rootCert, 0644))
	check(os.WriteFile("10-ML-DSA/Router/router.crt", routerCert, 0644))
	check(os.WriteFile("10-ML-DSA/Router/router.key", routerKey.Bytes(), 0600))
	check(os.WriteFile("10-ML-DSA/Router/root.crt", rootCert, 0644))
	check(os.WriteFile("10-ML-DSA/Collector/collector.crt", collectorCert, 0644))
	check(os.WriteFile("10-ML-DSA/Collector/collector.key", collectorKey.Bytes(), 0600))
}