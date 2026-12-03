package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// CORS configures CORS allowing configured origins and wildcard subdomains of baseDomain.
func CORS(allowedOrigins []string, baseDomain string) fiber.Handler {
	allowedSet := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		allowedSet[strings.ToLower(strings.TrimRight(o, "/"))] = struct{}{}
	}
	suffix := "." + strings.ToLower(baseDomain)

	return cors.New(cors.Config{
		AllowCredentials: true,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Tenant-Host, X-Request-ID",
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
		AllowOriginsFunc: func(origin string) bool {
			norm := strings.ToLower(strings.TrimRight(origin, "/"))
			if _, ok := allowedSet[norm]; ok {
				return true
			}
			// Allow https://{slug}.{baseDomain} and https://{baseDomain}
			stripped := strings.TrimPrefix(strings.TrimPrefix(norm, "https://"), "http://")
			host := strings.Split(stripped, ":")[0]
			return host == strings.ToLower(baseDomain) || strings.HasSuffix(host, suffix)
		},
	})
}
