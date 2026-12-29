package main

import (
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/binary"
	"crypto/x509"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	// ---------------- 1. CONNECT: dial the router (block 01) ----------------
	conn, err := net.Dial("tcp", "127.0.0.1:9339")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	// ---------------- 2. EPHEMERAL KEY: new for this connection (block 03) ----------------
	curve := ecdh.X25519()
	priv, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	myPub := priv.PublicKey().Bytes()

	// ---------------- 3. SEND A: my public key (block 03) ----------------
	conn.Write(myPub)

	// ---------------- 4. RECEIVE B + SIGNATURE: 32 + 64 bytes (block 04) ----------------
	peerBytes := make([]byte, 32)
	_, err = io.ReadFull(conn, peerBytes)
	if err != nil {
		panic(err)
	}
	signature := make([]byte, 64)
	_, err = io.ReadFull(conn, signature)
	if err != nil {
		panic(err)
	}

	// ---------------- 5. VERIFY: did the real router sign A,B? (block 04) ----------------
	// routerPub, err := os.ReadFile("4-Signatures/Collector/router.pub")
	// if err != nil {
	// 	panic(err)
	// }

		// read the certificate
		certLen := make([]byte, 2)
		_, err = io.ReadFull(conn, certLen)
		if err != nil {
			panic(err)
		}
		certBytes := make([]byte, binary.BigEndian.Uint16(certLen))
		_, err = io.ReadFull(conn, certBytes)
		if err != nil {
			panic(err)
		}
		cert, err := x509.ParseCertificate(certBytes)
		if err != nil {
			panic(err)
		}
	
		// load the one key I trust
		rootBytes, err := os.ReadFile("6-HKDF/Collector/root.crt")
		if err != nil {
			panic(err)
		}
		root, err := x509.ParseCertificate(rootBytes)
		if err != nil {
			panic(err)
		}
		trusted := x509.NewCertPool()
		trusted.AddCert(root)
	
		// signed by my root, and really router-17?
		_, err = cert.Verify(x509.VerifyOptions{Roots: trusted, DNSName: "router-17"})
		if err != nil {
			panic(err)
		}
		routerPub := cert.PublicKey.(ed25519.PublicKey)


	transcript := append(myPub, peerBytes...) // A then B, same order as the router
	if !ed25519.Verify(routerPub, transcript, signature) {
		panic("this is not the router")
	}

	// ---------------- 6. SHARED SECRET: my private + their public (block 03) ----------------
	peerPub, err := curve.NewPublicKey(peerBytes)
	if err != nil {
		panic(err)
	}
	
	// key, err := priv.ECDH(peerPub)
	// if err != nil {
	// 	panic(err)
	// }

	// // ---------------- 7. CIPHER: AES-GCM using that secret (block 02) ----------------
	// block, err := aes.NewCipher(key)
	// if err != nil {
	// 	panic(err)
	// }
	// gcm, err := cipher.NewGCM(block)
	// if err != nil {
	// 	panic(err)
	// }

		// ---------------- SHARED SECRET (block 03) ----------------
		secret, err := priv.ECDH(peerPub)
		if err != nil {
			panic(err)
		}
	
		// ---------------- HKDF: one key per direction (block 06) ----------------
		hash := sha256.Sum256(transcript)
		sendKey, err := hkdf.Key(sha256.New, secret, hash[:], "collector to router", 32)
		if err != nil {
			panic(err)
		}
		recvKey, err := hkdf.Key(sha256.New, secret, hash[:], "router to collector", 32)
		if err != nil {
			panic(err)
		}
		
		// have to remove if needs to have this implemented in stadard stuff
		fmt.Printf("send key: %x\nrecv key: %x\n", sendKey, recvKey) 
	
		sendGCM := newGCM(sendKey)
		recvGCM := newGCM(recvKey)

	// ---------------- 8. SEND REQUEST: new nonce, seal (block 02) ----------------
	nonce := make([]byte, 12)
	rand.Read(nonce)
	sealed := sendGCM.Seal(nil, nonce, []byte("get-optical-power"), nil)
	conn.Write(append(nonce, sealed...))

	// ---------------- 9. RECEIVE REPLY: split, check tag, open (block 02) ----------------
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		panic(err)
	}
	opened, err := recvGCM.Open(nil, buf[:12], buf[12:n], nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("collector got:", string(opened))
}

func newGCM(key []byte) cipher.AEAD {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}
	return gcm
}