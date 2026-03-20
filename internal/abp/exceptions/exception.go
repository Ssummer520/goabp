package exceptions

import (
	"fmt"
	"net/http"
)

type Exception interface {
	error
	Code() string
	HttpStatus() int
	Details() string
	WithDetails(details string) Exception
	GetInner() error
}

type ExceptionBase struct {
	code       string
	httpStatus int
	message    string
	details    string
	inner      error
}

func (e *ExceptionBase) Error() string {
	if e.inner != nil {
		return fmt.Sprintf("%s: %v", e.message, e.inner)
	}
	return e.message
}

func (e *ExceptionBase) Code() string    { return e.code }
func (e *ExceptionBase) HttpStatus() int { return e.httpStatus }
func (e *ExceptionBase) Details() string { return e.details }
func (e *ExceptionBase) GetInner() error { return e.inner }

func (e *ExceptionBase) WithDetails(details string) Exception {
	e.details = details
	return e
}

type InternalException struct {
	ExceptionBase
}

func NewInternalException(message string, inner error) *InternalException {
	return &InternalException{
		ExceptionBase: ExceptionBase{
			code:       "INTERNAL",
			httpStatus: http.StatusInternalServerError,
			message:    message,
			inner:      inner,
		},
	}
}

type ValidationException struct {
	ExceptionBase
}

func NewValidationException(message string, details string) *ValidationException {
	return &ValidationException{
		ExceptionBase: ExceptionBase{
			code:       "VALIDATION",
			httpStatus: http.StatusBadRequest,
			message:    message,
			details:    details,
		},
	}
}

type AuthorizationException struct {
	ExceptionBase
}

func NewAuthorizationException(message string) *AuthorizationException {
	return &AuthorizationException{
		ExceptionBase: ExceptionBase{
			code:       "UNAUTHORIZED",
			httpStatus: http.StatusUnauthorized,
			message:    message,
		},
	}
}

type ForbiddenException struct {
	ExceptionBase
}

func NewForbiddenException(message string) *ForbiddenException {
	return &ForbiddenException{
		ExceptionBase: ExceptionBase{
			code:       "FORBIDDEN",
			httpStatus: http.StatusForbidden,
			message:    message,
		},
	}
}

type NotFoundException struct {
	ExceptionBase
}

func NewNotFoundException(message string) *NotFoundException {
	return &NotFoundException{
		ExceptionBase: ExceptionBase{
			code:       "NOT_FOUND",
			httpStatus: http.StatusNotFound,
			message:    message,
		},
	}
}

type UserFriendlyException struct {
	ExceptionBase
}

func NewUserFriendlyException(code, message, details string) *UserFriendlyException {
	return &UserFriendlyException{
		ExceptionBase: ExceptionBase{
			code:       code,
			httpStatus: http.StatusBadRequest,
			message:    message,
			details:    details,
		},
	}
}

type EntityNotFoundException struct {
	ExceptionBase
}

func NewEntityNotFoundException(entityType, id string) *EntityNotFoundException {
	return &EntityNotFoundException{
		ExceptionBase: ExceptionBase{
			code:       "ENTITY_NOT_FOUND",
			httpStatus: http.StatusNotFound,
			message:    fmt.Sprintf("Entity of type %s with id %s was not found", entityType, id),
		},
	}
}

type AbpException struct {
	ExceptionBase
}

func NewAbpException(code, message string, httpStatus int) *AbpException {
	return &AbpException{
		ExceptionBase: ExceptionBase{
			code:       code,
			httpStatus: httpStatus,
			message:    message,
		},
	}
}
