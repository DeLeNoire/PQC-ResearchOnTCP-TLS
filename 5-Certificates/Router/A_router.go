package main

import (
	"encoding/binary"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/ed25519"
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	
// ---------------- 1. CONNECT: wait for the collector  ----------------


	listener, err := net.Listen("tcp", "127.0.0.1:9339")
	if err != nil {
		panic(err)
	}
	conn, err := listener.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()


// ---------------- 2. EPHEMERAL KEY: new for this connection  ---------

	// make a fresh private key for this connection
	curve := ecdh.X25519()
	priv, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}


// ---------------- 3. RECEIVE A: collector's public key  --------------


	peerBytes := make([]byte, 32) // read theirs
	_, err = io.ReadFull(conn, peerBytes)
	if err != nil {
		panic(err)
	}

	// conn.Write(priv.PublicKey().Bytes()) // send mine public key


// ---------------- 4. SIGN AND SEND: B + signature over A,B  ----------

	signKey, err := os.ReadFile("5-Certificates/Router/router.key")
	if err != nil {
		panic(err)
	}
	myPub := priv.PublicKey().Bytes()
	transcript := append(peerBytes, myPub...) // A then B
	signature := ed25519.Sign(signKey, transcript)
	//conn.Write(append(myPub, signature...))

// ---------------- 4. SIGN AND SEND: B + signature over A,B  ----------

	cert, err := os.ReadFile("5-Certificates/Router/router.crt")
	if err != nil {
		panic(err)
	}
	message := append(myPub, signature...)
	message = binary.BigEndian.AppendUint16(message, uint16(len(cert)))
	message = append(message, cert...)
	conn.Write(message)

	
// ---------------- 5. SHARED SECRET: my private + their public  -------

	peerPub, err := curve.NewPublicKey(peerBytes)
	if err != nil {
		panic(err)
	}
	key, err := priv.ECDH(peerPub) // my private + their public
	if err != nil {
		panic(err)
	}


// ---------------- 6. CIPHER: AES-GCM using that secret --------------


	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}


// ---------------- 7. RECEIVE REQUEST: split, check tag, open  --------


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


// ---------------- 8. SEND REPLY: new nonce, seal --------------------


	// seal the reply with a new nonce
	replyNonce := make([]byte, 12)
	rand.Read(replyNonce)
	reply := gcm.Seal(nil, replyNonce, []byte("optical-power=-3.2dBm"), nil)
	conn.Write(append(replyNonce, reply...))
}
