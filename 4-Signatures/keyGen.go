package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
)

func main() {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile("4-Signatures/Router/router.key", priv, 0600)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile("4-Signatures/Collector/router.pub", pub, 0644)
	if err != nil {
		panic(err)
	}
}