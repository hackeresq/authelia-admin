package authelia

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"github.com/go-crypt/crypt"
	"github.com/go-crypt/crypt/algorithm/argon2"
	"github.com/go-crypt/crypt/algorithm/pbkdf2"
)

// HashPassword hashes a user's password as Authelia's own defaults do.
func HashPassword(password string) (string, error) {
	hasher, err := argon2.New(argon2.WithProfileRFC9106LowMemory())
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	digest, err := hasher.Hash(password)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	return digest.Encode(), nil
}

// CheckPassword accepts every digest format Authelia accepts in its users file.
func CheckPassword(password, hash string) bool {
	valid, err := crypt.CheckPassword(password, hash)

	return err == nil && valid
}

// HashClientSecret hashes an OIDC client secret with PBKDF2-SHA512, the
// format Authelia recommends for clients.
func HashClientSecret(secret string) (string, error) {
	hasher, err := pbkdf2.New(pbkdf2.WithVariantName("sha512"), pbkdf2.WithIterations(310000), pbkdf2.WithKeyLength(64))
	if err != nil {
		return "", fmt.Errorf("hash client secret: %w", err)
	}

	digest, err := hasher.Hash(secret)
	if err != nil {
		return "", fmt.Errorf("hash client secret: %w", err)
	}

	return digest.Encode(), nil
}

// RandomSecret returns URL-safe text holding the given number of random bytes.
func RandomSecret(bytes int) string {
	buffer := make([]byte, bytes)
	rand.Read(buffer)

	return base64.RawURLEncoding.EncodeToString(buffer)
}
