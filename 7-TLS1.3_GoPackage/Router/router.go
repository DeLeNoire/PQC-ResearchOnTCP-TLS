package main

import (
	"crypto/ed25519"
	"crypto/tls"
	"fmt"
	"os"
)

func main() {
	// ---------------- 1. IDENTITY: certificate + private key (blocks 04, 05) ----------------
	cert, err := os.ReadFile("7-TLS1.3_GoPackage/Router/router.crt")
	if err != nil {
		panic(err)
	}
	key, err := os.ReadFile("7-TLS1.3_GoPackage/Router/router.key")
	if err != nil {
		panic(err)
	}
	identity := tls.Certificate{
		Certificate: [][]byte{cert},
		PrivateKey:  ed25519.PrivateKey(key),
	}

	// ---------------- 2. RULES: what this router accepts ----------------
	config := &tls.Config{
		MinVersion:             tls.VersionTLS13,
		CurvePreferences:       []tls.CurveID{tls.X25519}, // block 03
		Certificates:           []tls.Certificate{identity},
		SessionTicketsDisabled: true, // fewer packets to read for now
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