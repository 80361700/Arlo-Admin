package middleware

import (
	"net/http"
	"strings"

	"arlo-admin/internal/config"

	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowOrigin := resolveAllowOrigin(origin)
		if allowOrigin != "" {
			c.Header("Access-Control-Allow-Origin", allowOrigin)
			if allowOrigin != "*" {
				c.Header("Vary", "Origin")
				c.Header("Access-Control-Allow-Credentials", "true")
			}
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Requested-With")
			c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Content-Type")
			c.Header("Access-Control-Max-Age", "86400")
		}

		if c.Request.Method == http.MethodOptions {
			if allowOrigin == "" {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// resolveAllowOrigin
// - corsOrigins 为空：禁止跨域（不回 Allow-Origin）
// - 含 "*"：允许任意 Origin
// - 否则仅白名单中的 Origin 放行
func resolveAllowOrigin(requestOrigin string) string {
	origins := []string{}
	if config.GlobalConfig != nil {
		origins = config.GlobalConfig.Server.CorsOrigins
	}

	normalized := make([]string, 0, len(origins))
	for _, o := range origins {
		o = strings.TrimSpace(o)
		if o != "" {
			normalized = append(normalized, o)
		}
	}
	if len(normalized) == 0 {
		return ""
	}

	for _, o := range normalized {
		if o == "*" {
			return "*"
		}
	}
	if requestOrigin == "" {
		return ""
	}
	for _, o := range normalized {
		if strings.EqualFold(o, requestOrigin) {
			return requestOrigin
		}
	}
	return ""
}
