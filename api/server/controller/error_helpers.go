package controller

import (
	"errors"
	"net/http"

	"cvs/internal/models"
	svcErr "cvs/internal/service"

	"github.com/gofiber/fiber/v2"
)

// mapErrorToHTTPStatus maps a service-layer error to an HTTP status code and user-facing message
func mapErrorToHTTPStatus(err error) (int, string) {
	switch {
	case errors.Is(err, svcErr.ErrUserNotFound):
		return http.StatusNotFound, "user not found"

	case errors.Is(err, svcErr.ErrUserAlreadyExists):
		return http.StatusConflict, "user already exists"

	case errors.Is(err, svcErr.ErrExchangeNotFound):
		return http.StatusNotFound, "exchange not found"

	case errors.Is(err, svcErr.ErrExchangeAlreadyExists):
		return http.StatusConflict, "exchange already exists"

	case errors.Is(err, svcErr.ErrPairNotFound):
		return http.StatusNotFound, "pair not found"

	case errors.Is(err, svcErr.ErrPairAlreadyExists):
		return http.StatusConflict, "pair already exists"

	case errors.Is(err, svcErr.ErrSettingNotFound):
		return http.StatusNotFound, "setting not found"

	case errors.Is(err, svcErr.ErrSettingAlreadyExists):
		return http.StatusConflict, "setting already exists"

	case errors.Is(err, svcErr.ErrExchangeOrPairNotFound):
		return http.StatusBadRequest, "exchange or pair not found"

	case errors.Is(err, svcErr.ErrExchangeNameIsEmpty),
		errors.Is(err, svcErr.ErrPairNameIsEmpty),
		errors.Is(err, svcErr.ErrPasswordIsEmpty),
		errors.Is(err, svcErr.ErrExactValueBelowOne),
		errors.Is(err, svcErr.ErrIdBelowOne),
		errors.Is(err, svcErr.ErrExchangeIdBelowOne),
		errors.Is(err, svcErr.ErrPairIdBelowOne):
		return http.StatusBadRequest, "invalid input data"

	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

// respondWithServiceError maps a service error to the appropriate HTTP response
func respondWithServiceError(c *fiber.Ctx, logger interface{ Error(...interface{}) }, err error) error {
	status, msg := mapErrorToHTTPStatus(err)
	logger.Error(err)
	return c.Status(status).JSON(models.Response{Result: msg})
}
