package middleware

import (
	"log"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// NewSecurityAuditMiddleware logs requests to currently unauthenticated sensitive v1 routes
// without blocking or altering responses.
func NewSecurityAuditMiddleware(logger *log.Logger) echo.MiddlewareFunc {
	if logger == nil {
		logger = log.Default()
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			routePath := c.Path()
			if routePath == "" {
				routePath = req.URL.Path
			}

			if isAuditedSensitiveRoute(req.Method, routePath) {
				hasAuth := strings.TrimSpace(req.Header.Get("Authorization")) != ""
				logger.Printf(
					"[SECURITY-AUDIT] method=%s path=%s has_auth=%t ip=%s ua=%q",
					req.Method,
					req.URL.Path,
					hasAuth,
					c.RealIP(),
					req.UserAgent(),
				)
			}

			return next(c)
		}
	}
}

func isAuditedSensitiveRoute(method, routePath string) bool {
	if routePath == "/members" || strings.HasPrefix(routePath, "/members/") {
		return true
	}
	if method == http.MethodPost {
		switch routePath {
		case "/warta/upload", "/verse", "/schedules":
			return true
		}
	}
	return false
}
