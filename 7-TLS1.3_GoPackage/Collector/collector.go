package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

func main() {
	// ---------------- 1. TRUST: the one root I believe (block 05) ----------------
	rootBytes, err := os.ReadFile("7-TLS1.3_GoPackage/Collector/root.crt")
	if err != nil {
		panic(err)
	}
	root, err := x509.ParseCertificate(rootBytes)
	if err != nil {
		panic(err)
	}
	trusted := x509.NewCertPool()
	trusted.AddCert(root)

	// ---------------- 2. KEY LOG: lets Wireshark decrypt, lab only ----------------
	keyLog, err := os.Create("7-TLS1.3_GoPackage/keys.log")
	if err != nil {
		panic(err)
	}
	defer keyLog.Close()

	// ---------------- 3. RULES: what this collector accepts ----------------
	config := &tls.Config{
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: []tls.CurveID{tls.X25519}, // block 03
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