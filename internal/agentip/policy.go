// Package agentip verifies the address claimed by an agent against its connection.
package agentip

import "net"

type Policy struct {
	Subnet       *net.IPNet
	TrustedProxy net.IP
}

// Allows accepts one reported address in Subnet. Only the configured proxy
// may report an address different from its own connection address.
func (p Policy) Allows(remote string, values []string) bool {
	if p.Subnet == nil {
		return true
	}
	if len(values) != 1 {
		return false
	}
	agent := net.ParseIP(values[0])
	if agent == nil || !p.Subnet.Contains(agent) {
		return false
	}
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		return false
	}
	peer := net.ParseIP(host)
	return peer != nil && (peer.Equal(agent) || peer.Equal(p.TrustedProxy))
}
