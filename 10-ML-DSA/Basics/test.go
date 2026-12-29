package main

import (
	"crypto/mlkem"
	"fmt"
)

func main() {
	// collector: make a key pair, send the public half
	collectorPriv, err := mlkem.GenerateKey768()
	if err != nil {
		panic(err)
	}
	publicKey := collectorPriv.EncapsulationKey().Bytes()
	fmt.Println("collector sends public key:", len(publicKey), "bytes")

	// router: create a secret and lock it with that public key
	received, err := mlkem.NewEncapsulationKey768(publicKey)
	if err != nil {
		panic(err)
	}
	routerSecret, ciphertext := received.Encapsulate()
	fmt.Println("router sends ciphertext:   ", len(ciphertext), "bytes")

	// collector: unlock it
	collectorSecret, err := collectorPriv.Decapsulate(ciphertext)
	if err != nil {
		panic(err)
	}
	fmt.Printf("router secret:    %x\n", routerSecret)
	fmt.Printf("collector secret: %x\n", collectorSecret)
}