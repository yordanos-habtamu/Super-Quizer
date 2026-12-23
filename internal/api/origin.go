package api

import (
	"net/url"
	"strings"
)

// IsOriginAllowed checks whether origin matches an entry in allowedOrigins.
// Supports exact matches (e.g. "http://localhost:5173") and single-scheme wildcard
// subdomain patterns (e.g. "https://*.ngrok-free.app").
func IsOriginAllowed(origin string, allowedOrigins []string) bool {
	origin = strings.TrimSpace(origin)
	if origin == "" {
		return true
	}

	parsedOrigin, err := url.Parse(origin)
	if err != nil || parsedOrigin.Scheme == "" || parsedOrigin.Host == "" {
		return false
	}
	originScheme := strings.ToLower(parsedOrigin.Scheme)
	originHost := strings.ToLower(parsedOrigin.Hostname())

	for _, entry := range allowedOrigins {
		pattern := strings.TrimSpace(entry)
		if pattern == "" {
			continue
		}
		if pattern == "*" || strings.EqualFold(origin, pattern) {
			return true
		}

		// Wildcard subdomain pattern: scheme://*.domain.tld
		if idx := strings.Index(pattern, "://*."); idx > 0 {
			patScheme := strings.ToLower(pattern[:idx])
			patSuffix := strings.ToLower(pattern[idx+4:]) // ".domain.tld"
			if originScheme == patScheme && strings.HasSuffix(originHost, patSuffix) && len(originHost) > len(patSuffix) {
				return true
			}
		}
	}

	return false
}
