package main

import (
	"crypto/mldsa"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

func main() {
	// ---------------- 1. IDENTITY: certificate + private key (blocks 04, 05) ----------------
	cert, err := os.ReadFile("10-ML-DSA/Router/ica-router.crt")
	if err != nil {
		panic(err)
	}
	intermediate, err := os.ReadFile("10-ML-DSA/Router/ica-intermediate.crt")
	if err != nil {
		panic(err)
	}
	key, err := os.ReadFile("10-ML-DSA/Router/ica-router.key")
	if err != nil {
		panic(err)
	}
	signKey, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), key) // block 10
	if err != nil {
		panic(err)
	}
	identity := tls.Certificate{
		Certificate: [][]byte{cert, intermediate}, // own certificate first, never the root
		PrivateKey:  signKey,
	}

	// ---------------- 1b. TRUST: the root that signs collectors (block 08) ----------------
	rootBytes, err := os.ReadFile("10-ML-DSA/Router/ica-root.crt")
	if err != nil {
		panic(err)
	}
	root, err := x509.ParseCertificate(rootBytes)
	if err != nil {
		panic(err)
	}
	trusted := x509.NewCertPool()
	trusted.AddCert(root)

	// ---------------- 2. RULES: what this router accepts ----------------
	config := &tls.Config{
		MinVersion:             tls.VersionTLS13,
		CurvePreferences:       []tls.CurveID{tls.X25519MLKEM768}, // block 09
		Certificates:           []tls.Certificate{identity},
		ClientAuth:             tls.RequireAndVerifyClientCert, // block 08
		ClientCAs:              trusted,                        // block 08
		SessionTicketsDisabled: true,                           // fewer packets to read for now
	}

	// ---------------- 3. TALK: same as block 01 ----------------
	listener, err := tls.Listen("tcp", "127.0.0.1:9339", config)
	if err != nil {
		panic(err)
	}
	conn, err := listener.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	buf := make([]byte, 1024)
	n, err := conn.Read(buf) // the handshake happens inside this first Read
	if err != nil {
		panic(err)
	}
	fmt.Println("router got:", string(buf[:n]))

	conn.Write([]byte("optical-power=-3.2dBm"))
}