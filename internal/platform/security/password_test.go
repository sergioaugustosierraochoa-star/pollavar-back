package security

import (
	"errors"
	"strings"
	"testing"
)

type failingReader struct{}

func (failingReader) Read(_ []byte) (int, error) {
	return 0, errors.New("random failed")
}

func TestPBKDF2PasswordHasherHashAndCompare(t *testing.T) {
	hasher := NewPBKDF2PasswordHasher()

	encodedHash, err := hasher.Hash("supersecret")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}
	if !strings.HasPrefix(encodedHash, passwordHashAlgorithm+"$") {
		t.Fatalf("hash uses unexpected format: %s", encodedHash)
	}
	if !hasher.Compare("supersecret", encodedHash) {
		t.Fatal("Compare should accept the original password")
	}
	if hasher.Compare("wrong-password", encodedHash) {
		t.Fatal("Compare should reject a wrong password")
	}
}

func TestPBKDF2PasswordHasherHashReturnsRandomError(t *testing.T) {
	previousReader := passwordRandomReader
	passwordRandomReader = failingReader{}
	t.Cleanup(func() {
		passwordRandomReader = previousReader
	})

	if _, err := NewPBKDF2PasswordHasher().Hash("supersecret"); err == nil {
		t.Fatal("Hash should return random reader error")
	}
}

func TestPBKDF2PasswordHasherHashReturnsDerivationError(t *testing.T) {
	previousKeyLength := passwordKeyLength
	passwordKeyLength = 0
	t.Cleanup(func() {
		passwordKeyLength = previousKeyLength
	})

	if _, err := NewPBKDF2PasswordHasher().Hash("supersecret"); err == nil {
		t.Fatal("Hash should return key derivation error")
	}
}

func TestPBKDF2PasswordHasherCompareRejectsInvalidHashes(t *testing.T) {
	hasher := NewPBKDF2PasswordHasher()
	validSalt := "YWJjZA"

	tests := []string{
		"malformed",
		"other$1$" + validSalt + "$YWJjZA",
		passwordHashAlgorithm + "$bad$" + validSalt + "$YWJjZA",
		passwordHashAlgorithm + "$0$" + validSalt + "$YWJjZA",
		passwordHashAlgorithm + "$1$%%%$YWJjZA",
		passwordHashAlgorithm + "$1$" + validSalt + "$%%%",
		passwordHashAlgorithm + "$1$" + validSalt + "$",
	}

	for _, encodedHash := range tests {
		if hasher.Compare("supersecret", encodedHash) {
			t.Fatalf("Compare should reject invalid hash: %q", encodedHash)
		}
	}
}
