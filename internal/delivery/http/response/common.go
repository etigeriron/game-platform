// internal/delivery/http/response/common.go
package response

// HealthResponse 는 헬스 체크 응답이다.
type HealthResponse struct {
	Status string `json:"status"`
}
