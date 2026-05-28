package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	"github.com/lagneid/game-platform/internal/infrastructure/cache"
	"github.com/lagneid/game-platform/pkg/apperror"
	"github.com/lagneid/game-platform/pkg/response"
)

const (
	// GameIDKey 는 gin.Context에 저장되는 게임 ID 키이다.
	GameIDKey = "game_id"
	// GameKey 는 gin.Context에 저장되는 게임 엔티티 키이다.
	GameKey = "game"
)

// GameContext 는 URL 파라미터 또는 X-Game-ID 헤더에서 게임 ID를 파싱하고 검증하는 미들웨어이다.
// gameCache가 nil이면 캐시 없이 DB만 조회한다.
func GameContext(gameRepo repository.GameRepository, gameCache *cache.GameCache) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. URL 파라미터에서 game_id 추출 (우선)
		gameIDStr := c.Param("game_id")

		// 2. 없으면 X-Game-ID 헤더에서 추출
		if gameIDStr == "" {
			gameIDStr = c.GetHeader("X-Game-ID")
		}

		if gameIDStr == "" {
			response.Abort(c, apperror.ErrBadRequest("game_id가 필요합니다"))
			return
		}

		gameID, err := uuid.Parse(gameIDStr)
		if err != nil {
			response.Abort(c, apperror.ErrBadRequest("유효하지 않은 game_id 형식입니다"))
			return
		}

		// 3. 캐시 조회 시도
		var game *entity.Game
		if gameCache != nil {
			game, _ = gameCache.Get(c.Request.Context(), gameID)
		}

		// 4. 캐시 미스 시 DB 조회
		if game == nil {
			game, err = gameRepo.FindByID(c.Request.Context(), gameID)
			if err != nil {
				response.Abort(c, apperror.ErrInternal(err))
				return
			}
			if game == nil {
				response.Abort(c, apperror.ErrNotFound("GAME"))
				return
			}

			// 캐시에 저장
			if gameCache != nil {
				_ = gameCache.Set(c.Request.Context(), game)
			}
		}

		// 5. 점검 중이면 에러 반환
		if game.Status == entity.GameStatusMaintenance {
			response.Abort(c, apperror.ErrMaintenance("현재 점검 중입니다"))
			return
		}

		// 6. 비활성 게임이면 에러
		if game.Status == entity.GameStatusInactive {
			response.Abort(c, apperror.ErrBadRequest("비활성화된 게임입니다"))
			return
		}

		c.Set(GameIDKey, gameID)
		c.Set(GameKey, game)
		c.Next()
	}
}

// GetGameID 는 컨텍스트에서 게임 ID를 가져오는 헬퍼이다.
func GetGameID(c *gin.Context) uuid.UUID {
	v, _ := c.Get(GameIDKey)
	id, _ := v.(uuid.UUID)
	return id
}
