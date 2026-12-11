package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ClientIPDebug logs, at debug level, the connection address and the client-IP
// headers of each API request, to work out TRUSTED_PROXIES behind a host's proxy.
func ClientIPDebug(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if log.Core().Enabled(zap.DebugLevel) && strings.HasPrefix(c.Request.URL.Path, "/api/") {
			log.Debug("Client IP",
				zap.String("path", c.Request.URL.Path),
				zap.String("remote_addr", c.Request.RemoteAddr),
				zap.String("client_ip", c.ClientIP()),
				zap.String("x_forwarded_for", c.GetHeader("X-Forwarded-For")),
				zap.String("x_real_ip", c.GetHeader("X-Real-IP")),
				zap.String("cf_connecting_ip", c.GetHeader("CF-Connecting-IP")),
				zap.String("true_client_ip", c.GetHeader("True-Client-IP")),
			)
		}
		c.Next()
	}
}
