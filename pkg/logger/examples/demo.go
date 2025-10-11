package main

import (
	"fmt"
	"github.com/hinha/go-scheduler/pkg/logger"
)

// This is a simple demonstration of the encryption/decryption functionality
// Run with: go run pkg/logger/examples/demo.go

func main() {
	fmt.Println("=== Encrypted Logging Demo ===\n")

	// Example 1: Basic encryption
	fmt.Println("1. Basic Encryption/Decryption:")
	key := "my-secret-key-for-logs"
	plaintext := "Hello, World! This is sensitive data."

	encrypted, err := logger.Encrypt(plaintext, key)
	if err != nil {
		fmt.Printf("Error encrypting: %v\n", err)
		return
	}
	fmt.Printf("   Original:  %s\n", plaintext)
	fmt.Printf("   Encrypted: %s\n", encrypted)

	decrypted, err := logger.Decrypt(encrypted, key)
	if err != nil {
		fmt.Printf("Error decrypting: %v\n", err)
		return
	}
	fmt.Printf("   Decrypted: %s\n\n", decrypted)

	// Example 2: JSON data encryption
	fmt.Println("2. JSON Data Encryption:")
	jsonData := `{"username":"john","email":"john@example.com","action":"login"}`
	
	encryptedJSON, err := logger.Encrypt(jsonData, key)
	if err != nil {
		fmt.Printf("Error encrypting JSON: %v\n", err)
		return
	}
	fmt.Printf("   Original JSON:  %s\n", jsonData)
	fmt.Printf("   Encrypted:      %s\n", encryptedJSON)

	decryptedJSON, err := logger.Decrypt(encryptedJSON, key)
	if err != nil {
		fmt.Printf("Error decrypting JSON: %v\n", err)
		return
	}
	fmt.Printf("   Decrypted JSON: %s\n\n", decryptedJSON)

	// Example 3: Multiple encryptions produce different ciphertexts
	fmt.Println("3. Random IV - Same plaintext produces different ciphertexts:")
	encrypted1, _ := logger.Encrypt(plaintext, key)
	encrypted2, _ := logger.Encrypt(plaintext, key)
	
	fmt.Printf("   First encryption:  %s\n", encrypted1)
	fmt.Printf("   Second encryption: %s\n", encrypted2)
	fmt.Printf("   Are they equal?    %v\n\n", encrypted1 == encrypted2)

	// Example 4: No key means no encryption
	fmt.Println("4. Empty Key - No Encryption:")
	result, _ := logger.Encrypt(plaintext, "")
	fmt.Printf("   Original: %s\n", plaintext)
	fmt.Printf("   Result:   %s\n", result)
	fmt.Printf("   Same?     %v\n\n", result == plaintext)

	// Example 5: Usage in configuration
	fmt.Println("5. Usage in Application Configuration:")
	fmt.Println("   Add to configs/app.yaml:")
	fmt.Println("   security:")
	fmt.Println("     enable_log_encrypt: true")
	fmt.Println("     log_encryption_key: \"your-secret-key-here\"")
	fmt.Println("\n   The middleware will automatically encrypt request/response bodies in logs!")

	fmt.Println("\n=== Demo Complete ===")
}
