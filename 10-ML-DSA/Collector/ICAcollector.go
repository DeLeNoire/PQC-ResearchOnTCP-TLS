package main

import (
	"crypto/mldsa"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

func main() {
	// ---------------- 1. TRUST: the one root I believe (block 05) ----------------
	rootBytes, err := os.ReadFile("10-ML-DSA/Collector/ica-root.crt")
	if err != nil {
		panic(err)
	}
	root, err := x509.ParseCertificate(rootBytes)
	if err != nil {
		panic(err)
	}
	trusted := x509.NewCertPool()
	trusted.AddCert(root)

	// ---------------- 1b. IDENTITY: my certificate + private key (block 08) ----------------
	cert, err := os.ReadFile("10-ML-DSA/Collector/ica-collector.crt")
	if err != nil {
		panic(err)
	}
	intermediate, err := os.ReadFile("10-ML-DSA/Collector/ica-intermediate.crt")
	if err != nil {
		panic(err)
	}
	key, err := os.ReadFile("10-ML-DSA/Collector/ica-collector.key")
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

	// ---------------- 2. KEY LOG: lets Wireshark decrypt, lab only ----------------
	keyLog, err := os.Create("10-ML-DSA/ica-keys.log")
	if err != nil {
		panic(err)
	}
	defer keyLog.Close()

	// ---------------- 3. RULES: what this collector accepts ----------------
	config := &tls.Config{
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: []tls.CurveID{tls.X25519MLKEM768}, // block 09
		Certificates:     []tls.Certificate{identity},       // block 08
		RootCAs:          trusted,
		ServerName:       "router-17",
		KeyLogWriter:     keyLog,
	}

	// ---------------- 4. TALK: same as block 01 ----------------
	conn, err := tls.Dial("tcp", "127.0.0.1:9339", config) // whole handshake happens here
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	conn.Write([]byte("get-optical-power"))

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		panic(err)
	}
	fmt.Println("collector got:", string(buf[:n]))
}