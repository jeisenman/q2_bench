package main

import "testing"

func TestValidateAddress(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:4174", "127.0.0.2:8080", "[::1]:4174"} {
		if err := validateAddress(addr); err != nil {
			t.Errorf("loopback address %q rejected: %v", addr, err)
		}
	}
	for _, addr := range []string{":4174", "0.0.0.0:4174", "[::]:4174", "localhost:4174", "example.com:80", "127.0.0.1:0", "127.0.0.1:65536", "127.0.0.1:http", "127.0.0.1"} {
		if err := validateAddress(addr); err == nil {
			t.Errorf("unsafe or invalid address %q accepted", addr)
		}
	}
}
