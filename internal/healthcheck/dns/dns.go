package dns

import (
	"context"
	"fmt"
	"net"
	"net/netip"

	"github.com/qdm12/dns/v2/pkg/provider"
)

// Client is a simple plaintext UDP DNS client, to be used for healthchecks.
// Note the client connects to a DNS server only over UDP on port 53,
// because we don't want to use DoT or DoH and impact the TCP connections
// when running a healthcheck.
type Client struct {
	serverAddrs []netip.AddrPort
	dnsIPIndex  int
}

// New creates a new plaintext UDP DNS client. If ipv6 is true,
// the IPv6 addresses of the DNS providers are used instead
// of their IPv4 addresses.
func New(ipv6 bool) *Client {
	providers := []provider.Provider{
		provider.Cloudflare(),
		provider.Google(),
		provider.Quad9(),
		provider.OpenDNS(),
		provider.LibreDNS(),
		provider.Quadrant(),
		provider.CiraProtected(),
	}
	addrPorts := make([][]netip.AddrPort, 0, len(providers))
	for _, p := range providers {
		if ipv6 {
			addrPorts = append(addrPorts, p.Plain.IPv6)
		} else {
			addrPorts = append(addrPorts, p.Plain.IPv4)
		}
	}
	return &Client{
		serverAddrs: concatAddrPorts(addrPorts),
	}
}

func concatAddrPorts(addrs [][]netip.AddrPort) []netip.AddrPort {
	var result []netip.AddrPort
	for _, addrList := range addrs {
		result = append(result, addrList...)
	}
	return result
}

func (c *Client) Check(ctx context.Context) error {
	dnsAddr := c.serverAddrs[c.dnsIPIndex].String()
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
			dialer := net.Dialer{}
			return dialer.DialContext(ctx, "udp", dnsAddr)
		},
	}
	ips, err := resolver.LookupIP(ctx, "ip", "github.com")
	switch {
	case err != nil:
		c.dnsIPIndex = (c.dnsIPIndex + 1) % len(c.serverAddrs)
		return fmt.Errorf("with DNS server %s: %w", dnsAddr, err)
	case len(ips) == 0:
		c.dnsIPIndex = (c.dnsIPIndex + 1) % len(c.serverAddrs)
		return fmt.Errorf("with DNS server %s: no IPs found from DNS lookup", dnsAddr)
	default:
		return nil
	}
}
