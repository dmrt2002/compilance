package middleware

import (
	"log"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger returns a middleware that logs API requests
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		path := c.Request.URL.Path

		c.Writer.Header().Set("X-Response-Time", latency.String())

		var statusColor string
		switch {
		case statusCode >= 200 && statusCode < 300:
			statusColor = "\033[32m" // Green
		case statusCode >= 300 && statusCode < 400:
			statusColor = "\033[33m" // Yellow
		default:
			statusColor = "\033[31m" // Red
		}
		resetColor := "\033[0m"

		timestamp := "[" + start.Format("2006-01-02 15:04:05") + "] "
		status := statusColor + "[" + strconv.Itoa(statusCode) + "]" + resetColor
		logLine := timestamp + method + " " + path + " " + status + " " + latency.String() + " " + clientIP

		if statusCode >= 400 {
			errorMessage := c.Errors.String()
			if errorMessage == "" {
				errorMessage = "-"
			}
			logLine += " Error: " + errorMessage
		}
		logLine += "\n"

		if _, err := gin.DefaultWriter.Write([]byte(logLine)); err != nil {
			log.Printf("failed to write log: %v", err)
		}
	}
}
