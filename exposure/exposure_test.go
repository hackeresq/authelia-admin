package exposure

import (
	"net/http"
	"net/netip"
	"testing"
)

func TestOnlyPrivateOriginsAreAllowed(t *testing.T) {
	office := Guard{Networks: ParseNetworks("203.0.113.0/24, 2001:db8::7")}

	cases := []struct {
		name    string
		guard   Guard
		remote  string
		headers map[string]string
		allowed bool
	}{
		{"a LAN address", Guard{}, "192.168.1.20:5123", nil, true},
		{"this machine", Guard{}, "127.0.0.1:5123", nil, true},
		{"a Tailscale address", Guard{}, "100.101.102.103:5123", nil, true},
		{"IPv6 loopback", Guard{}, "[::1]:5123", nil, true},
		{"a public address", Guard{}, "8.8.8.8:5123", nil, false},
		{"a public IPv6 address", Guard{}, "[2606:4700::1111]:5123", nil, false},
		{"a proxy forwarding a LAN visitor", Guard{}, "172.18.0.5:4000", map[string]string{"X-Forwarded-For": "192.168.1.20"}, true},
		{"a proxy forwarding a public visitor", Guard{}, "172.18.0.5:4000", map[string]string{"X-Forwarded-For": "8.8.8.8"}, false},
		{"a visitor who adds a private address", Guard{}, "172.18.0.5:4000", map[string]string{"X-Forwarded-For": "10.0.0.1, 8.8.8.8"}, false},
		{"a tunnel's own header", Guard{}, "172.18.0.5:4000", map[string]string{"Cf-Connecting-Ip": "8.8.8.8"}, false},
		{"the standard Forwarded header", Guard{}, "172.18.0.5:4000", map[string]string{"Forwarded": `for="[2606:4700::1111]:443";proto=https`}, false},
		{"an allowed office network", office, "203.0.113.9:5123", nil, true},
		{"an allowed single address", office, "[2001:db8::7]:5123", nil, true},
		{"outside the allowed networks", office, "198.51.100.1:5123", nil, false},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			request, _ := http.NewRequest(http.MethodGet, "/", nil)
			request.RemoteAddr = test.remote
			for header, value := range test.headers {
				request.Header.Set(header, value)
			}

			allowed := true
			for _, address := range origins(request) {
				allowed = allowed && test.guard.allowed(address)
			}

			if allowed != test.allowed {
				t.Errorf("allowed = %v, want %v (origins %v)", allowed, test.allowed, origins(request))
			}
		})
	}
}

func TestParseNetworksSkipsWhatItCantRead(t *testing.T) {
	networks := ParseNetworks("10.1.0.0/16, nonsense, 203.0.113.7,")
	want := []netip.Prefix{netip.MustParsePrefix("10.1.0.0/16"), netip.MustParsePrefix("203.0.113.7/32")}

	if len(networks) != 2 || networks[0] != want[0] || networks[1] != want[1] {
		t.Errorf("ParseNetworks() = %v, want %v", networks, want)
	}
}
