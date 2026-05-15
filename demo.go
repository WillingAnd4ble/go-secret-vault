package main

import (
	"fmt"
	"secret_management_tool/encrypt"
	"secret_management_tool/vault"
)

func main() {
	secretKey := []byte("2b2f981f46e36feb99585d167b65b2f2")
	plaintext := "target value"

	nonce, ciphertext, err := encrypt.Encrypt(plaintext, secretKey)
	if err != nil {
		panic(err)
	}
	fmt.Printf("plaintext:  %s\n", plaintext)
	fmt.Printf("nonce:      %x\n", nonce)
	fmt.Printf("ciphertext: %x\n", ciphertext)

	// Set encrypts, Get decrypts.
	v := vault.NewMemoryValue("my-first-key", secretKey)
	if err := v.Set("demo-key", plaintext); err != nil {
		panic(err)
	}
	got, err := v.Get("demo-key")
	if err != nil {
		panic(err)
	}
	fmt.Printf("decrypted:  %s\n", got)
}