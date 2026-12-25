package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/jrjohn/arcana-cloud-go/internal/dto/response"
)

// errorReply is the response for one known service error.
type errorReply struct {
	err     error
	status  int
	message string
}

// respondError writes the reply of the first known error that matches err. An unknown error
// becomes a 500 with the fallback message, so its text never reaches the client.
func respondError(ctx *gin.Context, err error, fallback string, known ...errorReply) {
	for _, reply := range known {
		if errors.Is(err, reply.err) {
			ctx.JSON(reply.status, response.NewError[any](reply.message))
			return
		}
	}
	ctx.JSON(http.StatusInternalServerError, response.NewError[any](fallback))
}

// bindJSON reads the request body into req. On failure it writes a 400 and returns false.
func bindJSON(ctx *gin.Context, req any) bool {
	if err := ctx.ShouldBindJSON(req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.NewErrorWithDetails[any](msgValidationFailed, err.Error()))
		return false
	}
	return true
}

// requireParam reads a path parameter. When it is empty it writes a 400 and returns false.
func requireParam(ctx *gin.Context, name, message string) (string, bool) {
	value := ctx.Param(name)
	if value == "" {
		ctx.JSON(http.StatusBadRequest, response.NewError[any](message))
		return "", false
	}
	return value, true
}

// requireIDParam reads a numeric path parameter. When it is invalid it writes a 400 and returns false.
func requireIDParam(ctx *gin.Context, name, message string) (uint, bool) {
	id, err := strconv.ParseUint(ctx.Param(name), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.NewError[any](message))
		return 0, false
	}
	return uint(id), true
}
