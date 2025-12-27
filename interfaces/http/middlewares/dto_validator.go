package middlewares

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"movies-api-go/constants"
	"movies-api-go/infrastructure/errors"
	"movies-api-go/infrastructure/types"
	"movies-api-go/infrastructure/utils"
	"movies-api-go/infrastructure/validators"
)

func initCustomValidator() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation(validators.PASSWORD_KEY, validators.PasswordValidator)
		v.RegisterValidation(validators.PAGINATION_ORDER_KEY, validators.PaginationOrderValidator)
	}
}

func ValidateDto[T any]() gin.HandlerFunc {
	initCustomValidator()

	return func(ctx *gin.Context) {
		obj := new(T)

		if err := ctx.ShouldBind(obj); err != nil {
			// Should map to ValidationErrors
			errs, isValid := err.(validator.ValidationErrors)
			if isValid {
				mappedErrors := make([]*errors.TValidationError, 0)

				for _, validationErr := range errs {
					mappedErrors = append(mappedErrors, errors.ValidationError(
						utils.StringToSnakeCase(validationErr.Field()), // Fully qualified field name
						validationMessage(validationErr),
					))
				}

				ctx.AbortWithStatusJSON(http.StatusBadRequest, utils.ValidationErrorsResult(mappedErrors))
				return
			}

			// Binding / type error (e.g. "abc" → int)
			ctx.AbortWithStatusJSON(
				http.StatusBadRequest,
				utils.ErrorResult(http.StatusBadRequest, err),
			)
			return
		}

		if dv, ok := any(obj).(types.TDefaultValueParam); ok {
			dv.SetDefaultValue()
		}

		ctx.Set(constants.CTX_DTO_KEY, obj)
		ctx.Next()
	}
}

func validationMessage(e validator.FieldError) string {
	field := utils.StringToSnakeCase(e.Field())

	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s items", field, e.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s items", field, e.Param())
	case validators.PASSWORD_KEY:
		return fmt.Sprintf("%s %s", field, validators.PASSWORD_MESSAGE)
	case validators.PAGINATION_ORDER_KEY:
		return fmt.Sprintf("%s %s", field, validators.PAGINATION_ORDER_MESSAGE)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
