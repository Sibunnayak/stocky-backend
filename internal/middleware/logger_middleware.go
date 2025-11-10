package middleware

import (
    "time"

    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

var logger, _ = zap.NewProduction()
var sugar = logger.Sugar()

func LoggerMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        duration := time.Since(start)
        sugar.Infow("HTTP Request",
            "status", c.Writer.Status(),
            "method", c.Request.Method,
            "path", c.Request.URL.Path,
            "duration", duration,
            "client_ip", c.ClientIP(),
        )
    }
}
