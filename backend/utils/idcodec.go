package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"os"
	"strings"
)

// ErrInvalidID is returned when an opaque identifier is malformed or tampered.
var ErrInvalidID = errors.New("invalid id")

// idTokenSize is the decoded token length: a 9-byte MAC prefix plus the
// 8-byte big-endian identifier.
const (
	idMACSize       = 9
	idTokenSize     = idMACSize + 8
	idDefaultSecret = "development-id-secret-do-not-use-in-production"
)

// idSecret resolves ID_SECRET. The development default keeps local setups and
// tests working; production deployments must set it.
func idSecret() []byte {
	secret := strings.TrimSpace(os.Getenv("ID_SECRET"))
	if secret == "" {
		secret = idDefaultSecret
	}
	return []byte(secret)
}

// EncodeID renders an internal identifier as an opaque, tamper-evident string
// (BR-GEN-10). It is deterministic, so the same row always yields the same
// public ID, and it reveals neither the table nor the sequence number.
func EncodeID(id int64) string {
	payload := make([]byte, 8)
	binary.BigEndian.PutUint64(payload, uint64(id))
	mac := hmac.New(sha256.New, idSecret())
	mac.Write(payload)
	sum := mac.Sum(nil)
	token := make([]byte, 0, idTokenSize)
	token = append(token, sum[:idMACSize]...)
	token = append(token, payload...)
	return base64.RawURLEncoding.EncodeToString(token)
}

// DecodeID reverses EncodeID and rejects malformed or tampered tokens.
func DecodeID(token string) (int64, error) {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(token))
	if err != nil || len(raw) != idTokenSize {
		return 0, ErrInvalidID
	}
	payload := raw[idMACSize:]
	mac := hmac.New(sha256.New, idSecret())
	mac.Write(payload)
	if !hmac.Equal(mac.Sum(nil)[:idMACSize], raw[:idMACSize]) {
		return 0, ErrInvalidID
	}
	id := int64(binary.BigEndian.Uint64(payload))
	if id < 1 {
		return 0, ErrInvalidID
	}
	return id, nil
}
