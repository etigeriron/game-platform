// pkg/pagination/cursor.go
package pagination

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

const defaultLimit = 20
const maxLimit = 100

// Params 는 클라이언트로부터 받은 페이지네이션 파라미터이다.
type Params struct {
	Cursor string
	Limit  int
}

// CursorData 는 커서 내부에 인코딩된 데이터이다.
type CursorData struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

// ParseParams 는 요청에서 페이지네이션 파라미터를 파싱한다.
func ParseParams(c *gin.Context) Params {
	cursor := c.Query("cursor")

	limit, err := strconv.Atoi(c.Query("limit"))
	if err != nil || limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	return Params{
		Cursor: cursor,
		Limit:  limit,
	}
}

// DecodeCursor 는 base64로 인코딩된 커서를 디코딩한다.
func DecodeCursor(cursor string) (*CursorData, error) {
	if cursor == "" {
		return nil, nil
	}

	decoded, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return nil, fmt.Errorf("커서 디코딩 실패: %w", err)
	}

	var data CursorData
	if err := json.Unmarshal(decoded, &data); err != nil {
		return nil, fmt.Errorf("커서 파싱 실패: %w", err)
	}

	return &data, nil
}

// EncodeCursor 는 커서 데이터를 base64로 인코딩한다.
func EncodeCursor(data *CursorData) string {
	if data == nil {
		return ""
	}

	b, _ := json.Marshal(data)
	return base64.StdEncoding.EncodeToString(b)
}
