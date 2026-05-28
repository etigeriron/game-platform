// pkg/crypto/crypto.go
package crypto

import (
	"crypto/rand"
	"encoding/hex"
)

// GenerateRandomString 은 지정된 바이트 수의 랜덤 hex 문자열을 생성한다.
func GenerateRandomString(byteLength int) (string, error) {
	bytes := make([]byte, byteLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// GenerateAPIKey 는 32바이트(64자) API Key를 생성한다.
func GenerateAPIKey() (string, error) {
	return GenerateRandomString(32)
}

// GenerateAPISecret 는 64바이트(128자) API Secret를 생성한다.
func GenerateAPISecret() (string, error) {
	return GenerateRandomString(64)
}
