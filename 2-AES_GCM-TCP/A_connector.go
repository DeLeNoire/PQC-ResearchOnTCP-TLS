package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"net"
)

func main() {
	// same key as the router
	key := []byte("0123456789abcdef0123456789abcdef")
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}

	conn, err := net.Dial("tcp", "127.0.0.1:9339")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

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
