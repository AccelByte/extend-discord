package usertoken

import (
	"encoding/base64"
	"testing"
)

func TestTokenCryptorRoundTrip(t *testing.T) {
	t.Parallel()

	cryptor, err := NewTokenCryptor("test-master-secret", 1)
	if err != nil {
		t.Fatalf("NewTokenCryptor() error = %v", err)
	}

	const (
		refreshToken = "refresh-token-123"
		aad          = "namespace:user:key"
	)

	ciphertext, nonce, err := cryptor.Encrypt(refreshToken, aad)
	if err != nil {
		t.Fatalf("Encrypt() error = %v", err)
	}

	if ciphertext == "" || nonce == "" {
		t.Fatalf("Encrypt() returned empty ciphertext or nonce")
	}

	got, err := cryptor.Decrypt(ciphertext, nonce, aad)
	if err != nil {
		t.Fatalf("Decrypt() error = %v", err)
	}

	if got != refreshToken {
		t.Fatalf("Decrypt() got = %q, want %q", got, refreshToken)
	}
}

func TestTokenCryptorDecryptRejectsTamperedCiphertext(t *testing.T) {
	t.Parallel()

	cryptor, err := NewTokenCryptor("test-master-secret", 1)
	if err != nil {
		t.Fatalf("NewTokenCryptor() error = %v", err)
	}

	ciphertext, nonce, err := cryptor.Encrypt("refresh-token-123", "aad")
	if err != nil {
		t.Fatalf("Encrypt() error = %v", err)
	}

	rawCiphertext, err := base64.RawURLEncoding.DecodeString(ciphertext)
	if err != nil {
		t.Fatalf("DecodeString() error = %v", err)
	}
	if len(rawCiphertext) == 0 {
		t.Fatal("ciphertext is empty")
	}

	rawCiphertext[0] ^= 0x01
	tampered := base64.RawURLEncoding.EncodeToString(rawCiphertext)

	if _, err = cryptor.Decrypt(tampered, nonce, "aad"); err == nil {
		t.Fatal("Decrypt() expected error for tampered ciphertext, got nil")
	}
}
