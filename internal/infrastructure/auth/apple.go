package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lagneid/game-platform/internal/config"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// appleJWKS 는 Apple의 JSON Web Key Set이다.
type appleJWKS struct {
	Keys []appleJWK `json:"keys"`
}

// appleJWK 는 Apple의 개별 JSON Web Key이다.
type appleJWK struct {
	KTY string `json:"kty"`
	KID string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// appleIDTokenClaims 는 Apple ID 토큰 클레임이다.
type appleIDTokenClaims struct {
	jwt.RegisteredClaims
	Email         string `json:"email"`
	EmailVerified any    `json:"email_verified"`
}

// AppleProvider 는 Apple Sign-In 토큰 검증 프로바이더이다.
type AppleProvider struct {
	bundleID   string
	httpClient *http.Client
}

// NewAppleProvider 는 AppleProvider를 생성한다.
func NewAppleProvider(cfg *config.AppleConfig) *AppleProvider {
	return &AppleProvider{
		bundleID:   cfg.BundleID,
		httpClient: &http.Client{},
	}
}

// VerifyToken 은 Apple Identity Token을 검증한다.
func (p *AppleProvider) VerifyToken(ctx context.Context, token string) (*entity.SocialProfile, error) {
	// Apple 공개키 가져오기
	keys, err := p.fetchApplePublicKeys(ctx)
	if err != nil {
		return nil, err
	}

	// JWT 파싱 (헤더에서 kid 추출)
	parsedToken, err := jwt.ParseWithClaims(token, &appleIDTokenClaims{}, func(t *jwt.Token) (interface{}, error) {
		kid, ok := t.Header["kid"].(string)
		if !ok {
			return nil, fmt.Errorf("Apple 토큰 kid 없음")
		}

		for _, key := range keys.Keys {
			if key.KID == kid {
				return convertJWKToRSAPublicKey(key)
			}
		}
		return nil, fmt.Errorf("Apple 공개키를 찾을 수 없음 (kid=%s)", kid)
	})
	if err != nil {
		return nil, fmt.Errorf("Apple 토큰 검증 실패: %w", err)
	}

	claims, ok := parsedToken.Claims.(*appleIDTokenClaims)
	if !ok || !parsedToken.Valid {
		return nil, fmt.Errorf("Apple 토큰 클레임 파싱 실패")
	}

	// audience(bundle_id) 검증 (설정된 경우에만)
	if p.bundleID != "" {
		aud, _ := claims.GetAudience()
		found := false
		for _, a := range aud {
			if a == p.bundleID {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("Apple bundle_id 불일치")
		}
	}

	profile := &entity.SocialProfile{
		ProviderID: claims.Subject,
		Provider:   entity.AuthProviderApple,
	}
	if claims.Email != "" {
		profile.Email = &claims.Email
	}

	return profile, nil
}

func (p *AppleProvider) fetchApplePublicKeys(ctx context.Context) (*appleJWKS, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://appleid.apple.com/auth/keys", nil)
	if err != nil {
		return nil, fmt.Errorf("Apple JWKS 요청 생성 실패: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Apple JWKS 요청 실패: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Apple JWKS 응답 실패 (status=%d): %s", resp.StatusCode, body)
	}

	var keys appleJWKS
	if err := json.NewDecoder(resp.Body).Decode(&keys); err != nil {
		return nil, fmt.Errorf("Apple JWKS 파싱 실패: %w", err)
	}

	return &keys, nil
}

func convertJWKToRSAPublicKey(jwk appleJWK) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, fmt.Errorf("RSA N 디코딩 실패: %w", err)
	}

	eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, fmt.Errorf("RSA E 디코딩 실패: %w", err)
	}

	n := new(big.Int).SetBytes(nBytes)
	e := new(big.Int).SetBytes(eBytes)

	return &rsa.PublicKey{
		N: n,
		E: int(e.Int64()),
	}, nil
}
