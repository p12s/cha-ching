package rest

import (
	"github.com/gin-gonic/gin"
)

type errorResponse struct {
	Message string `json:"message"`
}

func newErrorResponse(c *gin.Context, statusCode int, userMessage string) {
	c.AbortWithStatusJSON(statusCode, errorResponse{userMessage})
}
