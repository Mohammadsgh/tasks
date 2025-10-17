package http

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"tasks/pkg/utils"
)

func TrackingIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		trackingID := uuid.NewString()
		ctx := context.WithValue(
			c.Request.Context(),
			utils.TrackingIDKey,
			trackingID,
		)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
