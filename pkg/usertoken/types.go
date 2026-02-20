package usertoken

import (
	"context"
	"errors"
	"time"
)

const (
	RecordKey       = "extend-discord-user-token-v1"
	recordVersion   = 1
	recordProvider  = "ags"
	defaultKeyLabel = "extend-discord/user-token-encryption"
)

var (
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	ErrUserAuthRequired     = errors.New("user authorization required")
)

// StoredRefreshToken is the decrypted refresh token data.
type StoredRefreshToken struct {
	RefreshToken     string
	RefreshExpiresAt time.Time
}

// RefreshTokenVault stores and retrieves encrypted AGS refresh tokens.
type RefreshTokenVault interface {
	SaveRefreshToken(ctx context.Context, userID, refreshToken string, refreshExpiresIn int32) error
	LoadRefreshToken(ctx context.Context, userID string) (*StoredRefreshToken, error)
	DeleteRefreshToken(ctx context.Context, userID string) error
}

// EncryptedRefreshTokenRecord is the CloudSave payload format.
type EncryptedRefreshTokenRecord struct {
	Version          int    `json:"version"`
	Provider         string `json:"provider"`
	Ciphertext       string `json:"ciphertext"`
	Nonce            string `json:"nonce"`
	RefreshExpiresAt int64  `json:"refreshExpiresAt,omitempty"`
	UpdatedAt        string `json:"updatedAt"`
	KeyVersion       int    `json:"keyVersion"`
}
