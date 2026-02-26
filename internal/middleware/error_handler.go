package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		ctx.Next()
		log.Printf("[%s] %s %s %d %s",
			ctx.Request.Method,
			ctx.Request.URL.Path,
			ctx.Request.URL.RawQuery,
			ctx.Writer.Status(),
			time.Since(start),
		)
	}
}

func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(ctx *gin.Context, recovered any) {
		log.Printf("panic recovered: %v", recovered)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	})
}
