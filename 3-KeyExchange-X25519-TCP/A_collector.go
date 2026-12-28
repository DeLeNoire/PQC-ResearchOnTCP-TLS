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
	conn, err := net.Dial("tcp", "127.0.0.1:9339")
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

	conn.Write(priv.PublicKey().Bytes()) // send mine

	peerBytes := make([]byte, 32) // read theirs
	_, err = io.ReadFull(conn, peerBytes)
	if err != nil {
		panic(err)
	}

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

	// seal the request, then send nonce || ciphertext
	nonce := make([]byte, 12)
	rand.Read(nonce)
	sealed := gcm.Seal(nil, nonce, []byte("get-optical-power"), nil)

	// pretending the change in the reply is a change in the data
	//sealed[0] ^= 1
	//fmt.Println("connector sent:", string(sealed)) //--> here the encrypted message as text is printed.

	conn.Write(append(nonce, sealed...))

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		panic(err)
	}

	// split what arrived, then open it
	opened, err := gcm.Open(nil, buf[:12], buf[12:n], nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("collector got:", string(opened))
}
