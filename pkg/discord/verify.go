// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"strconv"
	"time"
)

const (
	// MaxTimestampAge is the maximum age of a request timestamp (5 minutes).
	MaxTimestampAge = 5 * time.Minute

	// HeaderSignature is the Discord signature header name.
	HeaderSignature = "X-Signature-Ed25519"

	// HeaderTimestamp is the Discord timestamp header name.
	HeaderTimestamp = "X-Signature-Timestamp"
)

var (
	ErrInvalidPublicKey = errors.New("invalid public key: must be 64 hex characters")
	ErrMissingSignature = errors.New("missing signature header")
	ErrMissingTimestamp = errors.New("missing timestamp header")
	ErrInvalidSignature = errors.New("invalid signature")
	ErrTimestampTooOld  = errors.New("timestamp too old")
	ErrInvalidTimestamp = errors.New("invalid timestamp format")
)

// Verifier handles Discord request signature verification.
type Verifier struct {
	publicKey ed25519.PublicKey
}

// NewVerifier creates a new Verifier from a hex-encoded public key.
func NewVerifier(publicKeyHex string) (*Verifier, error) {
	if len(publicKeyHex) != 64 {
		return nil, ErrInvalidPublicKey
	}

	publicKeyBytes, err := hex.DecodeString(publicKeyHex)
	if err != nil {
		return nil, ErrInvalidPublicKey
	}

	return &Verifier{
		publicKey: ed25519.PublicKey(publicKeyBytes),
	}, nil
}

// Verify verifies the Discord request signature.
// signature: the X-Signature-Ed25519 header value (hex-encoded)
// timestamp: the X-Signature-Timestamp header value
// body: the raw request body
func (v *Verifier) Verify(signature, timestamp string, body []byte) error {
	if signature == "" {
		return ErrMissingSignature
	}
	if timestamp == "" {
		return ErrMissingTimestamp
	}

	// Validate timestamp age
	if err := v.validateTimestamp(timestamp); err != nil {
		return err
	}

	// Decode the signature from hex
	signatureBytes, err := hex.DecodeString(signature)
	if err != nil {
		return ErrInvalidSignature
	}

	// Construct the message: timestamp + body
	message := append([]byte(timestamp), body...)

	// Verify the Ed25519 signature
	if !ed25519.Verify(v.publicKey, message, signatureBytes) {
		return ErrInvalidSignature
	}

	return nil
}

// validateTimestamp checks if the timestamp is within acceptable range.
func (v *Verifier) validateTimestamp(timestamp string) error {
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return ErrInvalidTimestamp
	}

	requestTime := time.Unix(ts, 0)
	age := time.Since(requestTime)

	// Allow some clock skew in both directions
	if age > MaxTimestampAge || age < -MaxTimestampAge {
		return ErrTimestampTooOld
	}

	return nil
}
