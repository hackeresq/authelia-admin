// Package exposure keeps this application off the public internet. Whoever
// can sign in here controls every account Authelia protects, so a mistake in
// a port mapping or a proxy rule shouldn't be enough to expose its login form.
package exposure

import (
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"go.laravel.com/web"
)

// Guard refuses requests that come from a public address.
type Guard struct {
	// Networks are public networks to let through anyway, such as an office.
	Networks []netip.Prefix
	// AllowPublic turns the guard off, for an installation that is exposed
	// on purpose behind protection of its own.
	AllowPublic bool
}

// private are the networks a request may come from: loopback, private and
// link-local ranges, and the shared range that VPNs such as Tailscale use.
var private = []netip.Prefix{
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fe80::/10"),
}

// PrivateNetworks lists the networks a request may come from, for trusting
// the reverse proxies on them.
func PrivateNetworks() []string {
	networks := make([]string, len(private))
	for i, network := range private {
		networks[i] = network.String()
	}

	return networks
}

func (g Guard) Handle(r *web.Request, next web.Next) *web.Response {
	if g.AllowPublic {
		return next(r)
	}

	addresses := origins(r.Request)
	if resolved, err := netip.ParseAddr(r.IP()); err == nil {
		addresses = append(addresses, resolved)
	}

	for _, address := range addresses {
		if !g.allowed(address) {
			slog.WarnContext(r, "Refused a request from a public address.", "address", address.String())

			return web.Text(refusal).WithStatus(http.StatusForbidden)
		}
	}

	return next(r)
}

const refusal = `Authelia Admin isn't available from the internet.

Whoever can sign in here controls every account Authelia protects, so it only
answers requests from private networks: your LAN, a VPN, or the machine it
runs on.

If you reached this over a VPN or from an office with a public address, add
that network to ALLOWED_NETWORKS. To expose it on purpose, behind protection
of your own, set ALLOW_PUBLIC_ACCESS=true.
`

func (g Guard) allowed(address netip.Addr) bool {
	address = address.Unmap()

	for _, network := range append(private, g.Networks...) {
		if network.Contains(address) {
			return true
		}
	}

	return false
}

// origins returns every address the request may have come from: the peer
// that connected, and each address a proxy says it forwarded for. A visitor
// can add addresses to these headers but can't remove the one their proxy
// adds, so one public address anywhere means the request came from outside.
func origins(r *http.Request) []netip.Addr {
	var addresses []netip.Addr

	add := func(value string) {
		value = strings.Trim(strings.TrimSpace(value), `"`)
		if host, _, err := net.SplitHostPort(value); err == nil {
			value = host
		}
		if address, err := netip.ParseAddr(strings.Trim(value, "[]")); err == nil {
			addresses = append(addresses, address)
		}
	}

	add(r.RemoteAddr)

	for _, header := range []string{"X-Forwarded-For", "X-Real-Ip", "Cf-Connecting-Ip", "True-Client-Ip"} {
		for _, values := range r.Header.Values(header) {
			for _, value := range strings.Split(values, ",") {
				add(value)
			}
		}
	}

	for _, forwarded := range r.Header.Values("Forwarded") {
		for _, part := range strings.FieldsFunc(forwarded, func(r rune) bool { return r == ',' || r == ';' }) {
			if value, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(part)), "for="); ok {
				add(value)
			}
		}
	}

	return addresses
}

// ParseNetworks reads a comma-separated list of networks or addresses.
func ParseNetworks(list string) []netip.Prefix {
	var networks []netip.Prefix

	for _, item := range strings.Split(list, ",") {
		item = strings.TrimSpace(item)
		if network, err := netip.ParsePrefix(item); err == nil {
			networks = append(networks, network)
		} else if address, err := netip.ParseAddr(item); err == nil {
			networks = append(networks, netip.PrefixFrom(address, address.BitLen()))
		} else if item != "" {
			slog.Warn("ALLOWED_NETWORKS holds something that isn't a network or an address.", "value", item)
		}
	}

	return networks
}
