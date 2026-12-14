package middleware

import (
	"github.com/de2z/booking-api/core/requestid"
	"github.com/gin-gonic/gin"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(requestid.Header)
		if !requestid.IsValid(id) {
			id = requestid.New()
		}

		ctx := requestid.WithContext(c.Request.Context(), id)

		c.Request = c.Request.WithContext(ctx)

		c.Header(requestid.Header, id)

		c.Next()
	}
}
