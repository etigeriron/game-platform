// pkg/validator/validator.go
package validator

import (
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// RegisterCustomValidations 는 Gin의 기본 validator에 커스텀 검증 규칙을 등록한다.
func RegisterCustomValidations() error {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		if err := v.RegisterValidation("uuid", validateUUID); err != nil {
			return err
		}
	}
	return nil
}

func validateUUID(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	if len(val) != 36 {
		return false
	}
	for i, c := range val {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
		} else {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}
