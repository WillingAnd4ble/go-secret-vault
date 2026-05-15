package vault

import (
	"fmt"
	"secret_management_tool/encrypt"
)

type Stored struct {
	nonce  []byte
	cipher []byte
}

type Entry struct {
	encodingKey string

	secretKey []byte
	keyValues map[string]Stored
}

func NewMemoryValue(encodeKey string, secret []byte) *Entry {
	return &Entry{
		encodingKey: encodeKey,
		secretKey:   secret,
		keyValues:   make(map[string]Stored),
	}
}

// Set encrypts value and stores it under key.
func (e *Entry) Set(key, value string) error {
	nonce, ciphertext, err := encrypt.Encrypt(value, e.secretKey)
	if err != nil {
		return fmt.Errorf("encrypt: %w", err)
	}
	e.keyValues[key] = Stored{nonce: nonce, cipher: ciphertext}
	return nil
}

// Get looks up and decrypts the value stored under key.
func (e *Entry) Get(key string) (string, error) {
	stored, ok := e.keyValues[key]
	if !ok {
		return "", fmt.Errorf("key %q not found", key)
	}

	plaintext, err := encrypt.Decrypt(stored.nonce, stored.cipher, e.secretKey)
	if err != nil {
		return "", fmt.Errorf("decrypt: %w", err)
	}
	return string(plaintext), nil
}