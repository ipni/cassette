package cassette

import (
	"testing"

	"github.com/multiformats/go-multiaddr"
)

func TestIsPubliclyDialableAddr(t *testing.T) {
	tests := []struct {
		name string
		addr string
		want bool
	}{
		{"lowercase localhost", "/dns4/localhost/tcp/4001", false},
		{"uppercase LOCALHOST", "/dns4/LOCALHOST/tcp/4001", false},
		{"mixed case Localhost", "/dns/Localhost/tcp/4001", false},
		{"trailing dot localhost.", "/dns4/localhost./tcp/4001", false},
		{"subdomain of localhost", "/dns4/sub.localhost/tcp/4001", false},
		{"subdomain with trailing dot", "/dns6/Sub.Localhost./tcp/4001", false},
		{"public dns", "/dns4/example.com/tcp/4001", true},
		{"dns containing localhost suffix not subdomain", "/dns4/mylocalhost.com/tcp/4001", true},
		{"loopback ip4", "/ip4/127.0.0.1/tcp/4001", false},
		{"public ip4", "/ip4/8.8.8.8/tcp/4001", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ma, err := multiaddr.NewMultiaddr(tt.addr)
			if err != nil {
				t.Fatalf("NewMultiaddr(%q): %v", tt.addr, err)
			}
			if got := IsPubliclyDialableAddr(ma); got != tt.want {
				t.Fatalf("IsPubliclyDialableAddr(%q) = %v, want %v", tt.addr, got, tt.want)
			}
		})
	}
}
