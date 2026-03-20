package exceptions

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

type ExceptionHandler struct {
	logger *zap.Logger
	env    string
}

func NewExceptionHandler(logger *zap.Logger, env string) *ExceptionHandler {
	return &ExceptionHandler{logger: logger, env: env}
}

func (h *ExceptionHandler) Handle(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			h.logError(c, "PANIC", r)
			c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorResponse{
				Code:    "INTERNAL",
				Message: "An unexpected error occurred",
			})
		}
	}()
	c.Next()
}

func (h *ExceptionHandler) HandleException(c *gin.Context, err error) {
	ex, ok := err.(Exception)
	if !ok {
		h.logError(c, "INTERNAL", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL",
			Message: "An unexpected error occurred",
		})
		return
	}

	if ex.Code() == "INTERNAL" {
		h.logError(c, ex.Code(), err)
	}

	resp := ErrorResponse{
		Code:    ex.Code(),
		Message: ex.Message(),
		Details: ex.Details(),
	}

	if h.env == "Development" && ex.GetInner() != nil {
		resp.Details = ex.GetInner().Error()
	}

	c.JSON(ex.HttpStatus(), resp)
}

func (h *ExceptionHandler) logError(c *gin.Context, code string, err any) {
	h.logger.Error("request error",
		zap.String("path", c.Request.URL.Path),
		zap.String("method", c.Request.Method),
		zap.String("code", code),
		zap.Any("error", err),
	)
}

func ToErrorResponse(err error) ErrorResponse {
	if err == nil {
		return ErrorResponse{Code: "SUCCESS", Message: "ok"}
	}
	ex, ok := err.(Exception)
	if !ok {
		return ErrorResponse{Code: "INTERNAL", Message: err.Error()}
	}
	return ErrorResponse{
		Code:    ex.Code(),
		Message: ex.Message(),
		Details: ex.Details(),
	}
}

func (e ErrorResponse) ToJSON() []byte {
	b, _ := json.Marshal(e)
	return b
}

func LogError(logger *zap.Logger, c *gin.Context, err error) {
	logger.Error("request failed",
		zap.String("path", c.Request.URL.Path),
		zap.String("method", c.Request.Method),
		zap.Error(err),
	)
}

func LogInfo(logger *zap.Logger, msg string, fields ...zap.Field) {
	logger.Info(msg, fields...)
}

func LogDebug(logger *zap.Logger, msg string, fields ...zap.Field) {
	logger.Debug(msg, fields...)
}

func Must[T any](val T, err error) T {
	if err != nil {
		log.Panic(err)
	}
	return val
}
