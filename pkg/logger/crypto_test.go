package logger

import (
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	testCases := []struct {
		name      string
		plaintext string
		key       string
		wantErr   bool
	}{
		{
			name:      "Basic encryption and decryption",
			plaintext: "Hello, World!",
			key:       "test-secret-key-12345",
			wantErr:   false,
		},
		{
			name:      "JSON data encryption",
			plaintext: `{"user":"john","action":"login"}`,
			key:       "my-secret-key",
			wantErr:   false,
		},
		{
			name:      "Empty key returns plaintext",
			plaintext: "test data",
			key:       "",
			wantErr:   false,
		},
		{
			name:      "Long text encryption",
			plaintext: "This is a longer text that should be encrypted properly using CFB mode. It contains multiple sentences and special characters like @#$%.",
			key:       "encryption-key-32-characters-x",
			wantErr:   false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Encrypt
			encrypted, err := Encrypt(tc.plaintext, tc.key)
			if (err != nil) != tc.wantErr {
				t.Errorf("Encrypt() error = %v, wantErr %v", err, tc.wantErr)
				return
			}

			// If key is empty, encrypted should equal plaintext
			if tc.key == "" {
				if encrypted != tc.plaintext {
					t.Errorf("With empty key, encrypted = %v, want %v", encrypted, tc.plaintext)
				}
				return
			}

			// Verify that encrypted text is different from plaintext
			if encrypted == tc.plaintext {
				t.Errorf("Encrypted text should be different from plaintext")
			}

			// Decrypt
			decrypted, err := Decrypt(encrypted, tc.key)
			if (err != nil) != tc.wantErr {
				t.Errorf("Decrypt() error = %v, wantErr %v", err, tc.wantErr)
				return
			}

			// Verify decrypted text matches original plaintext
			if decrypted != tc.plaintext {
				t.Errorf("Decrypt() = %v, want %v", decrypted, tc.plaintext)
			}
		})
	}
}

func TestDecryptInvalidData(t *testing.T) {
	testCases := []struct {
		name       string
		ciphertext string
		key        string
		wantErr    bool
	}{
		{
			name:       "Invalid base64",
			ciphertext: "not-valid-base64!@#$",
			key:        "test-key",
			wantErr:    true,
		},
		{
			name:       "Too short ciphertext",
			ciphertext: "dGVzdA==", // "test" in base64, too short for CFB
			key:        "test-key",
			wantErr:    true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Decrypt(tc.ciphertext, tc.key)
			if (err != nil) != tc.wantErr {
				t.Errorf("Decrypt() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestEncryptDecryptConsistency(t *testing.T) {
	key := "consistent-key-for-testing"
	plaintext := "test message for consistency"

	// Encrypt the same text multiple times
	encrypted1, err := Encrypt(plaintext, key)
	if err != nil {
		t.Fatalf("First encryption failed: %v", err)
	}

	encrypted2, err := Encrypt(plaintext, key)
	if err != nil {
		t.Fatalf("Second encryption failed: %v", err)
	}

	// Due to random IV, encrypted values should be different
	if encrypted1 == encrypted2 {
		t.Error("Multiple encryptions should produce different ciphertexts due to random IV")
	}

	// But both should decrypt to the same plaintext
	decrypted1, err := Decrypt(encrypted1, key)
	if err != nil {
		t.Fatalf("First decryption failed: %v", err)
	}

	decrypted2, err := Decrypt(encrypted2, key)
	if err != nil {
		t.Fatalf("Second decryption failed: %v", err)
	}

	if decrypted1 != plaintext || decrypted2 != plaintext {
		t.Errorf("Decrypted texts don't match original: got %v and %v, want %v", decrypted1, decrypted2, plaintext)
	}
}
