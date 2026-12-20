// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"net/netip"
	"testing"
)

func TestAllowed(t *testing.T) {
	t.Parallel()
	tests := []struct {
		addr string
		want bool
	}{
		// Public addresses.
		{"8.8.8.8", true},
		{"93.184.216.34", true},
		{"1.1.1.1", true},
		{"2606:4700:4700::1111", true},
		{"2a00:1450:4001:81b::200e", true},
		{"::ffff:8.8.8.8", true},

		// Unspecified, loopback and broadcast.
		{"0.0.0.0", false},
		{"0.255.255.255", false},
		{"::", false},
		{"127.0.0.1", false},
		{"127.255.255.255", false},
		{"::1", false},
		{"255.255.255.255", false},

		// Private ranges and their edges.
		{"10.0.0.0", false},
		{"10.255.255.255", false},
		{"172.15.255.255", true},
		{"172.16.0.0", false},
		{"172.31.255.255", false},
		{"172.32.0.0", true},
		{"192.168.0.1", false},
		{"192.168.255.255", false},
		{"fc00::1", false},
		{"fdff:ffff:ffff:ffff:ffff:ffff:ffff:ffff", false},
		{"fe00::1", false},

		// Link local and multicast, which includes the metadata address.
		{"169.254.169.254", false},
		{"169.254.0.0", false},
		{"fe80::1", false},
		{"224.0.0.1", false},
		{"239.255.255.255", false},
		{"ff02::1", false},
		{"ff0e::1", false},

		// Carrier grade NAT.
		{"100.63.255.255", true},
		{"100.64.0.0", false},
		{"100.127.255.255", false},
		{"100.128.0.0", true},

		// IETF assignments, documentation and benchmarking.
		{"192.0.0.0", false},
		{"192.0.0.255", false},
		{"192.0.1.0", true},
		{"192.0.2.0", false},
		{"192.0.2.255", false},
		{"198.17.255.255", true},
		{"198.18.0.0", false},
		{"198.19.255.255", false},
		{"198.20.0.0", true},
		{"198.51.100.0", false},
		{"198.51.100.255", false},
		{"203.0.113.0", false},
		{"203.0.113.255", false},
		{"203.0.114.0", true},

		// Reserved.
		{"239.255.255.254", false},
		{"240.0.0.0", false},
		{"254.255.255.255", false},

		// IPv6 ranges that embed an IPv4 address or document.
		{"64:ff9b::", false},
		{"64:ff9b::808:808", false},
		{"64:ff9b::ffff:ffff", false},
		{"64:ff9b:1::1", false},
		{"64:ff9b:1:ffff:ffff:ffff:ffff:ffff", false},
		{"2001:db8::", false},
		{"2001:db8:ffff:ffff:ffff:ffff:ffff:ffff", false},
		{"2001:db7:ffff:ffff:ffff:ffff:ffff:ffff", true},
		{"2001:db9::", true},
		{"2002::", false},
		{"2002:ffff:ffff:ffff:ffff:ffff:ffff:ffff", false},
		{"2003::", true},

		// IPv4-mapped forms are judged as IPv4.
		{"::ffff:127.0.0.1", false},
		{"::ffff:10.1.2.3", false},
		{"::ffff:169.254.169.254", false},
		{"::ffff:192.168.1.1", false},
		{"::ffff:0.0.0.0", false},
	}
	for _, tt := range tests {
		t.Run(tt.addr, func(t *testing.T) {
			t.Parallel()
			addr := netip.MustParseAddr(tt.addr)
			if got := Allowed(addr); got != tt.want {
				t.Errorf("Allowed(%s) = %v, want %v", tt.addr, got, tt.want)
			}
		})
	}
}

func TestAllowedInvalid(t *testing.T) {
	t.Parallel()
	if Allowed(netip.Addr{}) {
		t.Error("the zero address is allowed")
	}
	if Allowed(netip.MustParseAddr("fe80::1%eth0")) {
		t.Error("an address with a zone is allowed")
	}
}
