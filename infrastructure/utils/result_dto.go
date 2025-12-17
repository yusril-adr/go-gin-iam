package utils

import (
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"movies-api-go/infrastructure/errors"
	"movies-api-go/infrastructure/types"
)

func SuccessResult(data interface{}) *types.TBaseResult {
	return &(types.TBaseResult{
		StatusCode: http.StatusOK,
		Data:       &data,
	})
}

func SuccessCreatedResult(data interface{}) *types.TBaseResult {
	return &(types.TBaseResult{
		StatusCode: http.StatusCreated,
		Data:       &data,
	})
}

func ErrorResult(status int, err error) *types.TErrorResult {
	return &(types.TErrorResult{
		StatusCode: status,
		Message:    err.Error(),
	})
}

func ErrorResultWithMessage(status int, message string) *types.TErrorResult {
	return &(types.TErrorResult{
		StatusCode: status,
		Message:    message,
	})
}

func ValidationErrorsResult(errs []*errors.TValidationError) *types.TValidationResult {
	return &(types.TValidationResult{
		Status: http.StatusBadRequest,
		Errors: errs,
	})
}

func PaginationBuilder[T any](items []T, meta types.TMetaResult) *types.TPaginationResult[T] {
	return &(types.TPaginationResult[T]{
		Items: &items,
		Meta:  &meta,
	})
}

func PaginationMetaBuilder(httpContext *gin.Context, total int) *types.TMetaResult {
	// Get query params
	page, _ := strconv.Atoi(httpContext.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(httpContext.DefaultQuery("per_page", "10"))

	// Calculate total page
	totalPage := int(math.Ceil(float64(total) / float64(perPage)))

	return &(types.TMetaResult{
		Page:      page,
		PerPage:   perPage,
		Total:     total,
		TotalPage: totalPage,
	})
}
