// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
)

func TestCheckAddr(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		addr    string
		blocked bool
	}{
		{"public v4", "93.184.216.34", false},
		{"public v6", "2606:2800:220:1:248:1893:25c8:1946", false},
		{"v4 mapped public", "::ffff:93.184.216.34", false},
		{"unspecified v4", "0.0.0.0", true},
		{"this network", "0.1.2.3", true},
		{"private 10", "10.0.0.1", true},
		{"private 172.16", "172.16.5.4", true},
		{"private 172.31", "172.31.255.255", true},
		{"public 172.32", "172.32.0.1", false},
		{"private 192.168", "192.168.1.1", true},
		{"loopback v4", "127.0.0.1", true},
		{"loopback v4 high", "127.255.255.254", true},
		{"cloud metadata", "169.254.169.254", true},
		{"link local v4", "169.254.1.1", true},
		{"carrier grade nat", "100.64.0.1", true},
		{"carrier grade nat top", "100.127.255.255", true},
		{"documentation 1", "192.0.2.10", true},
		{"documentation 2", "198.51.100.10", true},
		{"documentation 3", "203.0.113.10", true},
		{"benchmarking", "198.18.0.1", true},
		{"multicast v4", "224.0.0.1", true},
		{"broadcast", "255.255.255.255", true},
		{"reserved", "240.0.0.1", true},
		{"loopback v6", "::1", true},
		{"unspecified v6", "::", true},
		{"link local v6", "fe80::1", true},
		{"unique local v6", "fd00::1", true},
		{"unique local v6 fc", "fc00::1", true},
		{"multicast v6", "ff02::1", true},
		{"documentation v6", "2001:db8::1", true},
		{"documentation v6 3fff", "3fff::1", true},
		{"teredo", "2001:0:4136:e378:8000:63bf:3fff:fdd2", true},
		{"6to4 of a public address", "2002:5db8:d822::1", true},
		{"nat64", "64:ff9b::7f00:1", true},
		{"mapped loopback", "::ffff:127.0.0.1", true},
		{"mapped metadata", "::ffff:169.254.169.254", true},
		{"mapped private", "::ffff:10.1.2.3", true},
		{"zone", "fe80::1%eth0", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			addr, err := netip.ParseAddr(tt.addr)
			if err != nil {
				t.Fatal(err)
			}
			err = CheckAddr(addr)
			if tt.blocked && !errors.Is(err, ErrBlocked) {
				t.Errorf("CheckAddr(%s) = %v, want ErrBlocked", tt.addr, err)
			}
			if !tt.blocked && err != nil {
				t.Errorf("CheckAddr(%s) = %v, want nil", tt.addr, err)
			}
		})
	}
	t.Run("invalid address", func(t *testing.T) {
		t.Parallel()
		if err := CheckAddr(netip.Addr{}); !errors.Is(err, ErrBlocked) {
			t.Errorf("CheckAddr(zero) = %v, want ErrBlocked", err)
		}
	})
}

func TestGuardControl(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		network string
		address string
		blocked bool
	}{
		{"public https", "tcp4", "93.184.216.34:443", false},
		{"public http", "tcp4", "93.184.216.34:80", false},
		{"public v6 https", "tcp6", "[2606:2800:220:1:248:1893:25c8:1946]:443", false},
		{"other port", "tcp4", "93.184.216.34:8080", true},
		{"ssh port", "tcp4", "93.184.216.34:22", true},
		{"postgres port", "tcp4", "93.184.216.34:5432", true},
		{"udp", "udp4", "93.184.216.34:443", true},
		{"unix socket", "unix", "/var/run/docker.sock", true},
		{"loopback", "tcp4", "127.0.0.1:80", true},
		{"metadata", "tcp4", "169.254.169.254:80", true},
		{"private", "tcp4", "10.0.0.5:443", true},
		{"loopback v6", "tcp6", "[::1]:443", true},
		{"no port", "tcp4", "93.184.216.34", true},
		{"not an address", "tcp4", "example.com:443", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := guardControl(tt.network, tt.address, nil)
			if tt.blocked && !errors.Is(err, ErrBlocked) {
				t.Errorf("guardControl(%s, %s) = %v, want ErrBlocked", tt.network, tt.address, err)
			}
			if !tt.blocked && err != nil {
				t.Errorf("guardControl(%s, %s) = %v, want nil", tt.network, tt.address, err)
			}
		})
	}
}

// The guard sits in the dialer, so a name is judged by what it resolves to.
// localhost resolves to a loopback address on every machine, from the hosts
// file, with no network.
func TestDialerRefusesANameThatResolvesToLoopback(t *testing.T) {
	t.Parallel()
	dialer := net.Dialer{Control: guardControl}
	conn, err := dialer.DialContext(context.Background(), "tcp", "localhost:80")
	if err == nil {
		_ = conn.Close()
		t.Fatal("dial to localhost succeeded")
	}
	if !errors.Is(err, ErrBlocked) {
		t.Errorf("dial to localhost = %v, want ErrBlocked", err)
	}
}
