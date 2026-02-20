package usertoken

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"strconv"

	"golang.org/x/crypto/hkdf"
)

const (
	aesKeyLength = 32
	nonceLength  = 12
)

// TokenCryptor handles encryption/decryption for refresh token records.
type TokenCryptor struct {
	key        []byte
	keyVersion int
}

func NewTokenCryptor(masterSecret string, keyVersion int) (*TokenCryptor, error) {
	if masterSecret == "" {
		return nil, fmt.Errorf("master secret is required")
	}
	if keyVersion <= 0 {
		return nil, fmt.Errorf("key version must be positive")
	}

	key, err := deriveEncryptionKey(masterSecret, keyVersion)
	if err != nil {
		return nil, err
	}

	return &TokenCryptor{key: key, keyVersion: keyVersion}, nil
}

func (c *TokenCryptor) KeyVersion() int {
	return c.keyVersion
}

func (c *TokenCryptor) Encrypt(plaintext, aad string) (ciphertext, nonce string, err error) {
	if plaintext == "" {
		return "", "", fmt.Errorf("plaintext is required")
	}

	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", "", err
	}

	nonceRaw := make([]byte, nonceLength)
	if _, err = io.ReadFull(rand.Reader, nonceRaw); err != nil {
		return "", "", err
	}

	ciphertextRaw := gcm.Seal(nil, nonceRaw, []byte(plaintext), []byte(aad))
	return base64.RawURLEncoding.EncodeToString(ciphertextRaw), base64.RawURLEncoding.EncodeToString(nonceRaw), nil
}

func (c *TokenCryptor) Decrypt(ciphertext, nonce, aad string) (string, error) {
	if ciphertext == "" || nonce == "" {
		return "", fmt.Errorf("ciphertext and nonce are required")
	}

	ciphertextRaw, err := base64.RawURLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}

	nonceRaw, err := base64.RawURLEncoding.DecodeString(nonce)
	if err != nil {
		return "", fmt.Errorf("decode nonce: %w", err)
	}

	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	plaintext, err := gcm.Open(nil, nonceRaw, ciphertextRaw, []byte(aad))
	if err != nil {
		return "", fmt.Errorf("decrypt refresh token: %w", err)
	}

	return string(plaintext), nil
}

func buildAAD(namespace, userID, recordKey string, keyVersion int) string {
	return namespace + ":" + userID + ":" + recordKey + ":v" + strconv.Itoa(keyVersion)
}

func deriveEncryptionKey(masterSecret string, keyVersion int) ([]byte, error) {
	key := make([]byte, aesKeyLength)
	info := []byte(defaultKeyLabel + "/v" + strconv.Itoa(keyVersion))
	reader := hkdf.New(sha256.New, []byte(masterSecret), nil, info)
	if _, err := io.ReadFull(reader, key); err != nil {
		return nil, fmt.Errorf("derive encryption key: %w", err)
	}
	return key, nil
}
