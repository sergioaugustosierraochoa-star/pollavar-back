package security

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"strconv"
	"strings"

	"crypto/pbkdf2"
)

const (
	passwordHashAlgorithm  = "pbkdf2_sha256"
	passwordHashIterations = 210000
	passwordSaltBytes      = 16
	passwordKeyBytes       = 32
)

type PBKDF2PasswordHasher struct{}

var (
	passwordRandomReader io.Reader = rand.Reader
	passwordIterations             = passwordHashIterations
	passwordKeyLength              = passwordKeyBytes
)

func NewPBKDF2PasswordHasher() PBKDF2PasswordHasher {
	return PBKDF2PasswordHasher{}
}

func (h PBKDF2PasswordHasher) Hash(password string) (string, error) {
	salt := make([]byte, passwordSaltBytes)
	if _, err := io.ReadFull(passwordRandomReader, salt); err != nil {
		return "", err
	}

	key, err := pbkdf2.Key(sha256.New, password, salt, passwordIterations, passwordKeyLength)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"%s$%d$%s$%s",
		passwordHashAlgorithm,
		passwordIterations,
		base64.RawURLEncoding.EncodeToString(salt),
		base64.RawURLEncoding.EncodeToString(key),
	), nil
}

func (h PBKDF2PasswordHasher) Compare(password string, encodedHash string) bool {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 4 || parts[0] != passwordHashAlgorithm {
		return false
	}

	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations <= 0 {
		return false
	}

	salt, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}

	expectedKey, err := base64.RawURLEncoding.DecodeString(parts[3])
	if err != nil {
		return false
	}

	actualKey, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(expectedKey))
	if err != nil {
		return false
	}

	return subtle.ConstantTimeCompare(actualKey, expectedKey) == 1
}
