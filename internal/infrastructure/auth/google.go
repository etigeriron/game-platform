package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/lagneid/game-platform/internal/config"
	"github.com/lagneid/game-platform/internal/domain/entity"
)

// googleTokenInfo 는 Google tokeninfo API 응답이다.
type googleTokenInfo struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Aud           string `json:"aud"`
}

// GoogleProvider 는 Google OAuth 토큰 검증 프로바이더이다.
type GoogleProvider struct {
	clientID   string
	httpClient *http.Client
}

// NewGoogleProvider 는 GoogleProvider를 생성한다.
func NewGoogleProvider(cfg *config.GoogleConfig) *GoogleProvider {
	return &GoogleProvider{
		clientID:   cfg.ClientID,
		httpClient: &http.Client{},
	}
}

// VerifyToken 은 Google ID 토큰을 검증한다.
func (p *GoogleProvider) VerifyToken(ctx context.Context, token string) (*entity.SocialProfile, error) {
	url := "https://oauth2.googleapis.com/tokeninfo?id_token=" + token

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("Google tokeninfo 요청 생성 실패: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Google tokeninfo API 호출 실패: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Google 토큰 검증 실패 (status=%d): %s", resp.StatusCode, body)
	}

	var info googleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("Google tokeninfo 응답 파싱 실패: %w", err)
	}

	// Client ID 검증 (설정된 경우에만)
	if p.clientID != "" && info.Aud != p.clientID {
		return nil, fmt.Errorf("Google client_id 불일치: expected=%s, got=%s", p.clientID, info.Aud)
	}

	profile := &entity.SocialProfile{
		ProviderID: info.Sub,
		Provider:   entity.AuthProviderGoogle,
	}
	if info.Email != "" {
		profile.Email = &info.Email
	}

	return profile, nil
}
