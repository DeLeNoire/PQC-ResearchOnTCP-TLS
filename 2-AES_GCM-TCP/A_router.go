package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"net"
)

func main() {
	
	// same key as the collector
	key := []byte("0123456789abcdef0123456789abcdef")
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}

	// same as block 01
	listener, err := net.Listen("tcp", "127.0.0.1:9339")
	if err != nil {
		panic(err)
	}
	conn, err := listener.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()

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