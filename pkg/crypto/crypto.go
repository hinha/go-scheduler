package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
)

// Encrypt encrypts plaintext using AES-CFB with the given key
func Encrypt(plaintext string, key string) (string, error) {
	if key == "" {
		return plaintext, nil
	}

	// Derive a 32-byte key from the input key using SHA-256
	keyHash := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(keyHash[:])
	if err != nil {
		return "", err
	}

	// Convert plaintext to bytes
	plaintextBytes := []byte(plaintext)

	// Check for potential overflow in allocation size
	// Limit plaintext to reasonable size to prevent overflow
	const maxPlaintextSize = 1024 * 1024 // 1MB limit
	if len(plaintextBytes) > maxPlaintextSize {
		return "", errors.New("plaintext too large")
	}

	// Create a ciphertext byte slice with space for IV + encrypted data
	ciphertext := make([]byte, aes.BlockSize+len(plaintextBytes))

	// The IV needs to be unique, but not secure. It's common to include it at the beginning of the ciphertext.
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}

	// Encrypt the data
	stream := cipher.NewCFBEncrypter(block, iv)
	stream.XORKeyStream(ciphertext[aes.BlockSize:], plaintextBytes)

	// Return base64 encoded ciphertext
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts ciphertext using AES-CFB with the given key
func Decrypt(ciphertext string, key string) (string, error) {
	if key == "" {
		return ciphertext, nil
	}

	// Derive a 32-byte key from the input key using SHA-256
	keyHash := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(keyHash[:])
	if err != nil {
		return "", err
	}

	// Decode base64 ciphertext
	ciphertextBytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	// Check minimum length (IV + at least 1 byte of data)
	if len(ciphertextBytes) < aes.BlockSize {
		return "", errors.New("ciphertext too short")
	}

	// Extract IV from the beginning of the ciphertext
	iv := ciphertextBytes[:aes.BlockSize]
	ciphertextBytes = ciphertextBytes[aes.BlockSize:]

	// Decrypt the data
	stream := cipher.NewCFBDecrypter(block, iv)
	stream.XORKeyStream(ciphertextBytes, ciphertextBytes)

	return string(ciphertextBytes), nil
}

// HashJSON returns the md5 hash.
func HashJSON(payload []byte) string {
	hash := md5.Sum(payload)
	return hex.EncodeToString(hash[:])
}
