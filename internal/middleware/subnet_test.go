package middleware

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tomkqwe/metrics/internal/agentip"
)

func TestTrustedSubnet(t *testing.T) {
	for _, tc := range []struct {
		name, cidr string
		values     []string
		allowed    bool
	}{
		{"disabled", "", nil, true},
		{"inside IPv4", "192.0.2.0/24", []string{"192.0.2.255"}, true},
		{"inside IPv6", "2001:db8::/64", []string{"2001:db8::1"}, true},
		{"outside", "192.0.2.0/24", []string{"192.0.3.0"}, false},
		{"missing", "0.0.0.0/0", nil, false},
		{"invalid", "0.0.0.0/0", []string{"invalid"}, false},
		{"multiple", "0.0.0.0/0", []string{"192.0.2.1", "192.0.2.2"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var subnet *net.IPNet
			if tc.cidr != "" {
				var err error
				_, subnet, err = net.ParseCIDR(tc.cidr)
				if err != nil {
					t.Fatal(err)
				}
			}
			req := httptest.NewRequest(http.MethodPost, "/updates/", nil)
			if len(tc.values) > 0 {
				req.RemoteAddr = net.JoinHostPort(tc.values[0], "4321")
			}
			for _, value := range tc.values {
				req.Header.Add("X-Real-IP", value)
			}
			rec := httptest.NewRecorder()
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})
			WithTrustedSubnet(agentip.Policy{Subnet: subnet})(next).ServeHTTP(rec, req)
			want := http.StatusForbidden
			if tc.allowed {
				want = http.StatusNoContent
			}
			if rec.Code != want {
				t.Errorf("status = %d, want %d", rec.Code, want)
			}
		})
	}
}

func TestProxyMustMatchConnection(t *testing.T) {
	_, subnet, _ := net.ParseCIDR("192.0.2.0/24")
	policy := agentip.Policy{Subnet: subnet, TrustedProxy: net.ParseIP("198.51.100.1")}
	h := WithTrustedSubnet(policy)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	for _, tc := range []struct {
		peer, reported string
		want           int
	}{
		{"198.51.100.1", "192.0.2.1", 204},
		{"198.51.100.1", "203.0.113.5", 403},
		{"198.51.100.2", "192.0.2.1", 403},
		{"192.0.2.2", "192.0.2.1", 403},
	} {
		req := httptest.NewRequest(http.MethodPost, "/updates/", nil)
		req.RemoteAddr = net.JoinHostPort(tc.peer, "4567")
		req.Header.Set("X-Real-IP", tc.reported)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("peer %s reported %s: got %d, want %d", tc.peer, tc.reported, rec.Code, tc.want)
		}
	}
}
