package validators

import (
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func InitCustomValidator() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation(PASSWORD_KEY, PasswordValidator)
		v.RegisterValidation(PAGINATION_ORDER_KEY, PaginationOrderValidator)
	}
}
