// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// GenerateSignedToken creates an HMAC-SHA256 signed token containing a payload and timestamp.
// The returned token is base64url-encoded in the format: payload:timestamp:signature.
func GenerateSignedToken(secret, payload string) string {
	timestamp := time.Now().Unix()
	data := fmt.Sprintf("%s:%d", payload, timestamp)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(data))
	signature := hex.EncodeToString(mac.Sum(nil))

	return base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", data, signature)))
}

// VerifySignedToken decodes and verifies an HMAC-SHA256 signed token.
// Returns the original payload if the signature is valid and the token hasn't expired.
func VerifySignedToken(secret, token string, maxAge time.Duration) (string, error) {
	decoded, err := base64.URLEncoding.DecodeString(token)
	if err != nil {
		return "", fmt.Errorf("invalid token encoding: %w", err)
	}

	parts := strings.Split(string(decoded), ":")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid token format")
	}

	payload := parts[0]
	timestamp := parts[1]
	providedSig := parts[2]

	// Verify signature
	data := fmt.Sprintf("%s:%s", payload, timestamp)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(data))
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(providedSig), []byte(expectedSig)) {
		return "", fmt.Errorf("invalid token signature")
	}

	// Check timestamp validity
	var ts int64
	if _, err := fmt.Sscanf(timestamp, "%d", &ts); err != nil {
		return "", fmt.Errorf("invalid timestamp: %w", err)
	}

	if time.Since(time.Unix(ts, 0)) > maxAge {
		return "", fmt.Errorf("token expired")
	}

	return payload, nil
}
