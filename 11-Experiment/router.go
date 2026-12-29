package main

import (
	"crypto"
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"net"
	"os"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func read(path string) []byte {
	data, err := os.ReadFile(path)
	check(err)
	return data
}

// ---------------- SETUPS: which files and key exchange each one uses ----------------
func load(setup string) (chain [][]byte, key crypto.Signer, root []byte, curve tls.CurveID) {
	switch setup {
	case "today": // block 08
		dir := "8-mTLS/Router/"
		return [][]byte{read(dir + "router.crt")}, ed25519.PrivateKey(read(dir + "router.key")),
			read(dir + "root.crt"), tls.X25519
	case "pq": // block 10
		dir := "10-ML-DSA/Router/"
		k, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), read(dir+"router.key"))
		check(err)
		return [][]byte{read(dir + "router.crt")}, k, read(dir + "root.crt"), tls.X25519MLKEM768
	case "pq-ica": // block 10 with the intermediate
		dir := "10-ML-DSA/Router/"
		k, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), read(dir+"ica-router.key"))
		check(err)
		return [][]byte{read(dir + "ica-router.crt"), read(dir + "ica-intermediate.crt")}, k,
			read(dir + "ica-root.crt"), tls.X25519MLKEM768
	}
	panic("setup must be today, pq or pq-ica")
}

func main() {
	setup := flag.String("setup", "today", "today, pq or pq-ica")
	flag.Parse()

	chain, key, rootBytes, curve := load(*setup)
	root, err := x509.ParseCertificate(rootBytes)
	check(err)
	trusted := x509.NewCertPool()
	trusted.AddCert(root)

	config := &tls.Config{
		MinVersion:             tls.VersionTLS13,
		CurvePreferences:       []tls.CurveID{curve},
		Certificates:           []tls.Certificate{{Certificate: chain, PrivateKey: key}},
		ClientAuth:             tls.RequireAndVerifyClientCert,
		ClientCAs:              trusted,
		SessionTicketsDisabled: true,
	}

	listener, err := tls.Listen("tcp", ":9339", config) // any address, not only 127.0.0.1
	check(err)
	fmt.Println("router ready:", *setup)

	for { // keep answering, one connection after another
		conn, err := listener.Accept()
		check(err)
		go answer(conn)
	}
}

func answer(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 1024)
	_, err := conn.Read(buf)
	if err != nil {
		fmt.Println("router:", err)
		return
	}
	conn.Write([]byte("optical-power=-3.2dBm"))
}