package main

import (
	"crypto"
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"os"
	"time"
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
		dir := "8-mTLS/Collector/"
		return [][]byte{read(dir + "collector.crt")}, ed25519.PrivateKey(read(dir + "collector.key")),
			read(dir + "root.crt"), tls.X25519
	case "pq": // block 10
		dir := "10-ML-DSA/Collector/"
		k, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), read(dir+"collector.key"))
		check(err)
		return [][]byte{read(dir + "collector.crt")}, k, read(dir + "root.crt"), tls.X25519MLKEM768
	case "pq-ica": // block 10 with the intermediate
		dir := "10-ML-DSA/Collector/"
		k, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), read(dir+"ica-collector.key"))
		check(err)
		return [][]byte{read(dir + "ica-collector.crt"), read(dir + "ica-intermediate.crt")}, k,
			read(dir + "ica-root.crt"), tls.X25519MLKEM768
	}
	panic("setup must be today, pq or pq-ica")
}

func main() {
	setup := flag.String("setup", "today", "today, pq or pq-ica")
	addr := flag.String("addr", "router:9339", "where the router is")
	runs := flag.Int("runs", 30, "how many times to connect")
	label := flag.String("rtt", "0", "round trip in ms, only written to the output")
	flag.Parse()

	chain, key, rootBytes, curve := load(*setup)
	root, err := x509.ParseCertificate(rootBytes)
	check(err)
	trusted := x509.NewCertPool()
	trusted.AddCert(root)

	config := &tls.Config{
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: []tls.CurveID{curve},
		Certificates:     []tls.Certificate{{Certificate: chain, PrivateKey: key}},
		RootCAs:          trusted,
		ServerName:       "router-17",
	}

	for run := 1; run <= *runs; run++ {
		// ---------------- CLOCK: from dialling to the first telemetry reply ----------------
		start := time.Now()
		conn, err := tls.Dial("tcp", *addr, config)
		check(err)
		dialled := time.Since(start)

		conn.Write([]byte("get-optical-power"))
		buf := make([]byte, 1024)
		_, err = conn.Read(buf)
		check(err)
		replied := time.Since(start)
		conn.Close()

		// setup, round trip, run, dial ms, reply ms
		fmt.Printf("%s,%s,%d,%.2f,%.2f\n", *setup, *label, run,
			float64(dialled.Microseconds())/1000, float64(replied.Microseconds())/1000)
	}
}