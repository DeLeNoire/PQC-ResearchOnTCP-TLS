package main

import (
	"crypto/ed25519"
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
	rootPub, rootKey, err := ed25519.GenerateKey(rand.Reader)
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
	rootCert, err := x509.CreateCertificate(rand.Reader, rootInfo, rootInfo, rootPub, rootKey)
	check(err)

	// ---------------- 2. ROUTER: "this key belongs to router-17", signed by the root ----------------
	routerPub, routerKey, err := ed25519.GenerateKey(rand.Reader)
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
	routerCert, err := x509.CreateCertificate(rand.Reader, routerInfo, rootInfo, routerPub, rootKey)
	check(err)

	// ---------------- 2b. COLLECTOR: its own certificate, from the same root (block 08) ----------------
	collectorPub, collectorKey, err := ed25519.GenerateKey(rand.Reader)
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
	collectorCert, err := x509.CreateCertificate(rand.Reader, collectorInfo, rootInfo, collectorPub, rootKey)
	check(err)

	// ---------------- 3. HAND OUT: each machine gets only what it needs ----------------
	check(os.WriteFile("9-ML-Kem/CA/root.key", rootKey, 0600))
	check(os.WriteFile("9-ML-Kem/Collector/root.crt", rootCert, 0644))
	check(os.WriteFile("9-ML-Kem/Router/router.crt", routerCert, 0644))
	check(os.WriteFile("9-ML-Kem/Router/router.key", routerKey, 0600))
	check(os.WriteFile("9-ML-Kem/Router/root.crt", rootCert, 0644))
	check(os.WriteFile("9-ML-Kem/Collector/collector.crt", collectorCert, 0644))
	check(os.WriteFile("9-ML-Kem/Collector/collector.key", collectorKey, 0600))
}