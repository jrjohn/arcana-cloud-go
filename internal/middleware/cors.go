package middleware

import (
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CORSConfig holds CORS configuration
type CORSConfig struct {
	// AllowOrigins lists exact origins ("https://app.example.com"). "*" allows any
	// origin, but then no response allows credentials.
	AllowOrigins     []string
	AllowMethods     []string
	AllowHeaders     []string
	ExposeHeaders    []string
	AllowCredentials bool
	MaxAge           time.Duration
}

// DefaultCORSConfig returns the CORS configuration for the given origins.
// Without any, no other origin can read a response.
func DefaultCORSConfig(allowOrigins ...string) CORSConfig {
	return CORSConfig{
		AllowOrigins: allowOrigins,
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD",
		},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Accept", "Authorization",
			"X-Requested-With", "X-Request-ID",
		},
		ExposeHeaders: []string{
			"Content-Length", "X-Request-ID",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
}

const anyOrigin = "*"

// resolveAllowedOrigin returns the Access-Control-Allow-Origin value, or "" if origin is not
// allowed. A wildcard is answered with a literal "*", never with the caller's origin: browsers
// refuse credentials for "*", but accept them for a reflected origin.
func resolveAllowedOrigin(origin string, allowOrigins []string) string {
	if origin == "" {
		return ""
	}
	if slices.Contains(allowOrigins, origin) {
		return origin
	}
	if slices.Contains(allowOrigins, anyOrigin) {
		return anyOrigin
	}
	return ""
}

// applyOriginHeaders tells the browser whether this origin may read the response
func applyOriginHeaders(c *gin.Context, cfg CORSConfig, allowOrigin string) {
	c.Header("Access-Control-Allow-Origin", allowOrigin)
	if cfg.AllowCredentials && allowOrigin != anyOrigin {
		c.Header("Access-Control-Allow-Credentials", "true")
	}
	if len(cfg.ExposeHeaders) > 0 {
		c.Header("Access-Control-Expose-Headers", joinStrings(cfg.ExposeHeaders))
	}
}

// applyPreflightHeaders sets the CORS preflight response headers
func applyPreflightHeaders(c *gin.Context, cfg CORSConfig) {
	c.Header("Access-Control-Allow-Methods", joinStrings(cfg.AllowMethods))
	c.Header("Access-Control-Allow-Headers", joinStrings(cfg.AllowHeaders))
	c.Header("Access-Control-Max-Age", formatMaxAge(cfg.MaxAge))
}

// CORS returns a CORS middleware with the given configuration
func CORS(config CORSConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowOrigin := resolveAllowedOrigin(c.Request.Header.Get("Origin"), config.AllowOrigins)
		preflight := c.Request.Method == http.MethodOptions

		// The answer depends on the caller's origin, so a shared cache must not mix them up
		c.Writer.Header().Add("Vary", "Origin")
		if allowOrigin != "" {
			applyOriginHeaders(c, config, allowOrigin)
			if preflight {
				applyPreflightHeaders(c, config)
			}
		}
		if preflight {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func joinStrings(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += ", " + strs[i]
	}
	return result
}

func formatMaxAge(d time.Duration) string {
	return strconv.Itoa(int(d.Seconds()))
}
