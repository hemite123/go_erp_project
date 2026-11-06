package util

import (
	"github.com/gin-gonic/gin"
)

func ResponseMessage(code int, message string, data any) gin.H {
	return gin.H{
		"code":    code,
		"message": message,
		"data":    data,
	}
}
