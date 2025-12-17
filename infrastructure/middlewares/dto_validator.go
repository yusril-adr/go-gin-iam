package middlewares

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"movies-api-go/constants"
	"movies-api-go/infrastructure/errors"
	"movies-api-go/infrastructure/utils"
)

func ValidateDto[T any]() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		obj := new(T)

		if err := ctx.ShouldBindJSON(obj); err != nil {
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

				ctx.JSON(http.StatusBadRequest, utils.ValidationErrorsResult(mappedErrors))
				return
			}

			panic(err.Error())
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
		return fmt.Sprintf("%s must be at least %s characters", field, e.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, e.Param())
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
