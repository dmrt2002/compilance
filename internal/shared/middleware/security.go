package middleware

import (
	"github.com/gin-gonic/gin"
)

// SecurityHeaders adds recommended security headers for Gin middleware
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		w := c.Writer

		// Prevent clickjacking
		w.Header().Set("X-Frame-Options", "DENY")
		// Prevent MIME sniffing
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Cross-site scripting protection
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		// Enforce HTTPS (HSTS)
		w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		// Content Security Policy
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		// Referrer Policy
		w.Header().Set("Referrer-Policy", "no-referrer")

		c.Next() // call the next handler
	}
}
