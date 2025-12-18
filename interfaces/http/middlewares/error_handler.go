package middlewares

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"movies-api-go/constants"
	"movies-api-go/infrastructure/config"
	appErr "movies-api-go/infrastructure/errors"
	"movies-api-go/infrastructure/utils"
)

func ErrorHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {

				// For most Http errors
				if err, ok := rec.(*appErr.AppError); ok {
					ctx.JSON(err.StatusCode, utils.ErrorResult(err.StatusCode, err))
					ctx.Abort()
					return
				}

				if err, ok := rec.(*appErr.TValidationError); ok {
					mapErrs := make([]*appErr.TValidationError, 0)
					mapErrs = append(mapErrs, err)
					ctx.JSON(http.StatusBadRequest, utils.ValidationErrorsResult(mapErrs))
					ctx.Abort()
					return
				}

				resp := utils.ErrorResultWithMessage(http.StatusInternalServerError, "Internal server error")

				trace := string(debug.Stack())
				errString := fmt.Sprintf("%s\n%s", rec, trace)
				logrus.Error(errString)

				// 🔥 dev only
				if config.APP_ENV == constants.APP_ENV_DEV {
					resp.Trace = trace
				}

				ctx.JSON(
					http.StatusInternalServerError,
					resp,
				)
				ctx.Abort()
			}
		}()

		ctx.Next()
	}
}
