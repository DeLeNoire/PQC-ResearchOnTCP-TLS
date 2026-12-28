package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
	"io"
	"net"
)

func main() {
	
	listener, err := net.Listen("tcp", "127.0.0.1:9339")
	if err != nil {
		panic(err)
	}
	conn, err := listener.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	// make a fresh private key for this connection
	curve := ecdh.X25519()
	priv, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}

	peerBytes := make([]byte, 32) // read theirs
	_, err = io.ReadFull(conn, peerBytes)
	if err != nil {
		panic(err)
	}

	conn.Write(priv.PublicKey().Bytes()) // send mine

	peerPub, err := curve.NewPublicKey(peerBytes)
	if err != nil {
		panic(err)
	}
	key, err := priv.ECDH(peerPub) // my private + their public
	if err != nil {
		panic(err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		panic(err)
	}

	// split what arrived, then open it
	nonce := buf[:12]
	sealed := buf[12:n]
	opened, err := gcm.Open(nil, nonce, sealed, nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("router got:", string(opened))

	// seal the reply with a new nonce
	replyNonce := make([]byte, 12)
	rand.Read(replyNonce)
	reply := gcm.Seal(nil, replyNonce, []byte("optical-power=-3.2dBm"), nil)
	conn.Write(append(replyNonce, reply...))
}
