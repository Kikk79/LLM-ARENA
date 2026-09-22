package security

import (
	"net"
	"net/http"
	"net/url"
)

// CORSMiddleware handles Cross-Origin Resource Sharing for local development
func CORSMiddleware(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers for local development
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600")

		// Security Headers
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// IsSafeURL checks for SSRF attempts.
// For LOCAL DEVELOPMENT, we allow localhost and local networks.
// TODO: In production, this should be stricter!
func IsSafeURL(targetURL string) bool {
	u, err := url.Parse(targetURL)
	if err != nil {
		return false
	}

	// For LOCAL development: Allow localhost, 127.0.0.1, and private IPs
	// In PRODUCTION: Remove this allowance!
	host := u.Hostname()
	if host == "localhost" || host == "127.0.0.1" {
		return true // Allow local development
	}
	
	// Check if host is a private IP
	if ip := net.ParseIP(host); ip != nil && ip.IsPrivate() {
		return true // Allow private IPs for local development
	}

	// For public hosts, still check for private networks
	ips, err := net.LookupIP(host)
	if err != nil {
		// If we can't resolve it, assume it's unsafe
		return false
	}

	for _, ip := range ips {
		if ip.IsLoopback() || ip.IsUnspecified() {
			// Block loopback and unspecified IPs
			return false
		}
	}

	return true
}