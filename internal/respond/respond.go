package respond

import (
	"github.com/de2z/booking-api/core/requestid"
	"github.com/de2z/booking-api/core/response"
	"github.com/gin-gonic/gin"
)

func OK(c *gin.Context, status int, data any) {
	c.JSON(status, response.OK(data))
}

func Error(c *gin.Context, status int, code, message string) {
	reqID := requestid.FromContext(c.Request.Context())
	c.AbortWithStatusJSON(status, response.Fail(code, message, reqID))
}
