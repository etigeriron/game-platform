package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"

	"github.com/lagneid/game-platform/internal/config"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/crypto"
)

// AdminTokenClaims 는 관리자 JWT 토큰의 클레임이다.
type AdminTokenClaims struct {
	jwt.RegisteredClaims
	AdminID string `json:"admin_id"`
	Email   string `json:"email"`
	Role    string `json:"role"`
	Name    string `json:"name"`
}

// AdminTokenPair 는 관리자 토큰 쌍이다.
type AdminTokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// Service 는 관리자 비즈니스 로직 서비스이다.
type Service struct {
	adminRepo    repository.AdminRepository
	auditLogRepo repository.AuditLogRepository
	gameRepo     repository.GameRepository
	jwtSecret    []byte
	accessTTL    time.Duration
	refreshTTL   time.Duration
	logger       zerolog.Logger
}

// NewService 는 Admin Service를 생성한다.
func NewService(
	adminRepo repository.AdminRepository,
	auditLogRepo repository.AuditLogRepository,
	gameRepo repository.GameRepository,
	cfg *config.AdminConfig,
	logger zerolog.Logger,
) *Service {
	return &Service{
		adminRepo:    adminRepo,
		auditLogRepo: auditLogRepo,
		gameRepo:     gameRepo,
		jwtSecret:    []byte(cfg.JWT.Secret),
		accessTTL:    cfg.JWT.AccessTokenTTL,
		refreshTTL:   cfg.JWT.RefreshTokenTTL,
		logger:       logger,
	}
}

// --- 인증 ---

// Login 은 관리자 로그인을 처리한다.
func (s *Service) Login(ctx context.Context, req *entity.AdminLoginRequest, ipAddress string) (*AdminTokenPair, *entity.Admin, error) {
	admin, err := s.adminRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, nil, apperror.ErrInternal(err)
	}
	if admin == nil {
		return nil, nil, apperror.ErrValidation("이메일 또는 비밀번호가 일치하지 않습니다", nil)
	}

	if admin.Status != entity.AdminStatusActive {
		return nil, nil, apperror.ErrValidation("비활성화된 계정입니다", nil)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		return nil, nil, apperror.ErrValidation("이메일 또는 비밀번호가 일치하지 않습니다", nil)
	}

	tokenPair, err := s.generateAdminTokenPair(admin)
	if err != nil {
		return nil, nil, apperror.ErrInternal(err)
	}

	// 감사 로그
	s.recordAuditLog(ctx, admin, "admin_login", "admin", admin.ID.String(), nil, ipAddress)

	s.logger.Info().
		Str("admin_id", admin.ID.String()).
		Str("email", admin.Email).
		Msg("관리자 로그인 성공")

	return tokenPair, admin, nil
}

// ValidateAdminToken 은 관리자 JWT 토큰을 검증한다.
func (s *Service) ValidateAdminToken(tokenStr string) (*AdminTokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &AdminTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("예상하지 못한 서명 방식: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*AdminTokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("유효하지 않은 토큰")
	}

	return claims, nil
}

// --- 관리자 CRUD ---

// CreateAdmin 은 새 관리자를 생성한다.
func (s *Service) CreateAdmin(ctx context.Context, req *entity.CreateAdminRequest, operatorID uuid.UUID, operatorEmail, ipAddress string) (*entity.Admin, error) {
	// 이메일 중복 체크
	existing, err := s.adminRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if existing != nil {
		return nil, apperror.ErrConflict("ADMIN", "이미 사용 중인 이메일입니다")
	}

	// 비밀번호 해싱
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	admin := &entity.Admin{
		Email:        req.Email,
		PasswordHash: string(hash),
		Name:         req.Name,
		Role:         entity.AdminRole(req.Role),
		GameScopes:   req.GameScopes,
		Status:       entity.AdminStatusActive,
	}

	created, err := s.adminRepo.Create(ctx, admin)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	s.logger.Info().
		Str("admin_id", created.ID.String()).
		Str("email", created.Email).
		Msg("관리자 생성")

	return created, nil
}

// GetAdmin 은 관리자 정보를 조회한다.
func (s *Service) GetAdmin(ctx context.Context, id uuid.UUID) (*entity.Admin, error) {
	admin, err := s.adminRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if admin == nil {
		return nil, apperror.ErrNotFound("ADMIN")
	}
	return admin, nil
}

// UpdateAdmin 은 관리자 정보를 수정한다.
func (s *Service) UpdateAdmin(ctx context.Context, id uuid.UUID, req *entity.UpdateAdminRequest, operatorID uuid.UUID, operatorEmail, ipAddress string) (*entity.Admin, error) {
	admin, err := s.adminRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if admin == nil {
		return nil, apperror.ErrNotFound("ADMIN")
	}

	changes := map[string]interface{}{}

	if req.Name != nil {
		admin.Name = *req.Name
		changes["name"] = *req.Name
	}
	if req.Role != nil {
		admin.Role = entity.AdminRole(*req.Role)
		changes["role"] = *req.Role
	}
	if req.GameScopes != nil {
		admin.GameScopes = *req.GameScopes
		changes["game_scopes"] = *req.GameScopes
	}
	if req.Status != nil {
		admin.Status = entity.AdminStatus(*req.Status)
		changes["status"] = *req.Status
	}
	if req.Password != nil {
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, apperror.ErrInternal(err)
		}
		admin.PasswordHash = string(hash)
		changes["password"] = "changed"
	}

	updated, err := s.adminRepo.Update(ctx, admin)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	return updated, nil
}

// DeleteAdmin 은 관리자를 삭제한다.
func (s *Service) DeleteAdmin(ctx context.Context, id uuid.UUID, operatorID uuid.UUID, operatorEmail, ipAddress string) error {
	admin, err := s.adminRepo.FindByID(ctx, id)
	if err != nil {
		return apperror.ErrInternal(err)
	}
	if admin == nil {
		return apperror.ErrNotFound("ADMIN")
	}

	if err := s.adminRepo.Delete(ctx, id); err != nil {
		return apperror.ErrInternal(err)
	}

	s.logger.Info().
		Str("admin_id", id.String()).
		Msg("관리자 삭제")

	return nil
}

// ListAdmins 는 관리자 목록을 조회한다.
func (s *Service) ListAdmins(ctx context.Context) ([]*entity.Admin, error) {
	admins, err := s.adminRepo.List(ctx)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return admins, nil
}

// --- 게임 관리 ---

// CreateGame 은 새 게임을 생성한다.
func (s *Service) CreateGame(ctx context.Context, req *entity.CreateGameRequest, operatorID uuid.UUID, operatorEmail, ipAddress string) (*entity.Game, error) {
	game := &entity.Game{
		Name:        req.Name,
		PackageName: req.PackageName,
		Status:      entity.GameStatusActive,
		Settings:    req.Settings,
	}

	// API Key/Secret 자동 생성
	apiKey, err := generateRandomHex(16)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	apiSecret, err := generateRandomHex(32)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	game.APIKey = apiKey
	game.APISecret = apiSecret

	created, err := s.gameRepo.Create(ctx, game)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	s.logger.Info().
		Str("game_id", created.ID.String()).
		Str("name", created.Name).
		Msg("게임 생성")

	return created, nil
}

// UpdateGame 은 게임 정보를 수정한다.
func (s *Service) UpdateGame(ctx context.Context, id uuid.UUID, req *entity.UpdateGameRequest, operatorID uuid.UUID, operatorEmail, ipAddress string) (*entity.Game, error) {
	game, err := s.gameRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if game == nil {
		return nil, apperror.ErrNotFound("GAME")
	}

	changes := map[string]interface{}{}

	if req.Name != nil {
		game.Name = *req.Name
		changes["name"] = *req.Name
	}
	if req.PackageName != nil {
		game.PackageName = *req.PackageName
		changes["package_name"] = *req.PackageName
	}
	if req.Status != nil {
		game.Status = entity.GameStatus(*req.Status)
		changes["status"] = *req.Status
	}
	if req.Settings != nil {
		game.Settings = *req.Settings
		changes["settings"] = "updated"
	}

	updated, err := s.gameRepo.Update(ctx, game)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}

	return updated, nil
}

// ListGames 는 게임 목록을 조회한다.
func (s *Service) ListGames(ctx context.Context) ([]*entity.Game, error) {
	games, err := s.gameRepo.List(ctx)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return games, nil
}

// GetGame 은 게임 상세 정보를 조회한다.
func (s *Service) GetGame(ctx context.Context, id uuid.UUID) (*entity.Game, error) {
	game, err := s.gameRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if game == nil {
		return nil, apperror.ErrNotFound("GAME")
	}
	return game, nil
}

// --- 게임 스코프 ---

// HasGameScope 는 관리자가 해당 게임에 접근 가능한지 확인한다.
func (s *Service) HasGameScope(ctx context.Context, adminID, gameID uuid.UUID) (bool, error) {
	admin, err := s.adminRepo.FindByID(ctx, adminID)
	if err != nil {
		return false, err
	}
	if admin == nil {
		return false, nil
	}

	// super_admin, admin은 모든 게임 접근 가능
	if admin.Role == entity.AdminRoleSuperAdmin || admin.Role == entity.AdminRoleAdmin {
		return true, nil
	}

	// game_scopes 체크
	for _, scope := range admin.GameScopes {
		if scope == gameID {
			return true, nil
		}
	}
	return false, nil
}

// --- 감사 로그 ---

// GetAuditLog 은 감사 로그 상세를 조회한다.
func (s *Service) GetAuditLog(ctx context.Context, id uuid.UUID) (*entity.AuditLog, error) {
	log, err := s.auditLogRepo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	if log == nil {
		return nil, apperror.ErrNotFound("AUDIT_LOG")
	}
	return log, nil
}

// ListAuditLogs 는 최근 감사 로그 목록을 조회한다. search 파라미터가 있으면 관리자 이름/이메일로 검색한다.
func (s *Service) ListAuditLogs(ctx context.Context, limit int, search string) ([]*entity.AuditLog, error) {
	if limit <= 0 {
		limit = 50
	}

	if search != "" {
		logs, err := s.auditLogRepo.SearchByAdminName(ctx, search, limit)
		if err != nil {
			return nil, apperror.ErrInternal(err)
		}
		return logs, nil
	}

	logs, err := s.auditLogRepo.ListRecent(ctx, limit)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return logs, nil
}

// ListAuditLogsByAdmin 은 특정 관리자의 감사 로그를 조회한다.
func (s *Service) ListAuditLogsByAdmin(ctx context.Context, adminID uuid.UUID, limit int) ([]*entity.AuditLog, error) {
	if limit <= 0 {
		limit = 50
	}
	logs, err := s.auditLogRepo.ListByAdmin(ctx, adminID, limit)
	if err != nil {
		return nil, apperror.ErrInternal(err)
	}
	return logs, nil
}

// --- 내부 헬퍼 ---

func (s *Service) generateAdminTokenPair(admin *entity.Admin) (*AdminTokenPair, error) {
	now := time.Now()

	// Access Token
	accessClaims := AdminTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "game-platform-admin",
		},
		AdminID: admin.ID.String(),
		Email:   admin.Email,
		Role:    string(admin.Role),
		Name:    admin.Name,
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessStr, err := accessToken.SignedString(s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("admin access token 생성 실패: %w", err)
	}

	// Refresh Token
	refreshClaims := AdminTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "game-platform-admin",
		},
		AdminID: admin.ID.String(),
		Email:   admin.Email,
		Role:    string(admin.Role),
		Name:    admin.Name,
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshStr, err := refreshToken.SignedString(s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("admin refresh token 생성 실패: %w", err)
	}

	return &AdminTokenPair{
		AccessToken:  accessStr,
		RefreshToken: refreshStr,
		ExpiresIn:    int64(s.accessTTL.Seconds()),
	}, nil
}

func (s *Service) recordAuditLog(ctx context.Context, admin *entity.Admin, action, resourceType, resourceID string, details map[string]interface{}, ipAddress string) {
	log := &entity.AuditLog{
		AdminID:      admin.ID,
		AdminEmail:   admin.Email,
		AdminName:    admin.Name,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Details:      details,
		IPAddress:    ipAddress,
	}
	if err := s.auditLogRepo.Create(ctx, log); err != nil {
		s.logger.Error().Err(err).Str("action", action).Msg("감사 로그 기록 실패")
	}
}

func generateRandomHex(byteLen int) (string, error) {
	return crypto.GenerateRandomString(byteLen)
}
