package middleware

import (
	"net/http"

	"github.com/tomkqwe/metrics/internal/agentip"
)

// WithTrustedSubnet restricts metric submissions to the configured agent subnet.
func WithTrustedSubnet(policy agentip.Policy) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if policy.Subnet == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			values := r.Header.Values("X-Real-IP")
			if !policy.Allows(r.RemoteAddr, values) {
				http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
