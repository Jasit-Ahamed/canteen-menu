package apperr

import (
	"canteen-menu/internal/domain"
	"errors"
)

type AppError struct {
	Code    string
	Message string
	Status  int
}

func (e *AppError) Error() string { return e.Message }

func NewValidation(msg string) *AppError {
	return &AppError{Code: "VALIDATION", Message: msg, Status: 400}
}

func NewUnauthorized(msg string) *AppError {
	return &AppError{Code: "UNAUTHORIZED", Message: msg, Status: 401}
}

func From(err error) *AppError {
	switch {
	case errors.Is(err, domain.ErrItemNotFound):
		return &AppError{"NOT_FOUND", err.Error(), 404}
	case errors.Is(err, domain.ErrDuplicateItem):
		return &AppError{"DUPLICATE_ITEM", err.Error(), 409}
		
	// Add the new meal error here:
	case errors.Is(err, domain.ErrInvalidDay),
	    errors.Is(err,domain.ErrInvaildMeal),
		errors.Is(err, domain.ErrInvalidName),
		errors.Is(err, domain.ErrInvalidType):
		return &AppError{"VALIDATION", err.Error(), 400}
		
	default:
		return &AppError{"INTERNAL", "internal server error", 500}
	}
}
