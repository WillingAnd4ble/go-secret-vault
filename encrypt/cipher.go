package encrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
)

// Encrypt seals plainText with AES-256-GCM and returns the (nonce, ciphertext)
// pair. secretKey must be 16, 24, or 32 bytes long.
func Encrypt(plainText string, secretKey []byte) ([]byte, []byte, error) {
	block, err := aes.NewCipher(secretKey)
	if err != nil {
		return nil, nil, fmt.Errorf("aes.NewCipher: %w", err)
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, fmt.Errorf("cipher.NewGCM: %w", err)
	}

	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, fmt.Errorf("read random nonce: %w", err)
	}

	ciphertext := aesgcm.Seal(nil, nonce, []byte(plainText), nil)
	return nonce, ciphertext, nil
}

// Decrypt reverses Encrypt and returns the plaintext.
func Decrypt(nonce, ciphertext, secretKey []byte) ([]byte, error) {
	block, err := aes.NewCipher(secretKey)
	if err != nil {
		return nil, fmt.Errorf("aes.NewCipher: %w", err)
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("cipher.NewGCM: %w", err)
	}

	plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("aesgcm.Open: %w", err)
	}
	return plaintext, nil
}
