// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package config

import (
	"strings"
	"testing"
)

const static = minimal + `
[network]
first_address = "172.20.7.250/16"
gateway = "172.20.0.1"
nameservers = ["172.20.0.1"]
search = ["corp.example.com"]
routes = [{ to = "172.21.0.0/16", via = "172.20.0.85" }]
`

func TestAddress(t *testing.T) {
	c, err := Parse([]byte(static))
	if err != nil {
		t.Fatal(err)
	}
	for vmid, want := range map[int]string{7000: "172.20.7.250/16", 7001: "172.20.7.251/16", 7006: "172.20.8.0/16", 7099: "172.20.8.93/16"} {
		if got := c.Address(vmid).String(); got != want {
			t.Errorf("VM %d has %s, want %s", vmid, got, want)
		}
	}
}

func TestNetworkErrors(t *testing.T) {
	first := `first_address = "172.20.7.250/16"`
	for name, tc := range map[string]struct{ from, to, want string }{
		"not an address":     {first, `first_address = "172.20.7/16"`, "network.first_address must be"},
		"IPv6":               {first, `first_address = "fd00::1/64"`, "network.first_address must be"},
		"no prefix length":   {first, `first_address = "172.20.7.250"`, "network.first_address must be"},
		"network address":    {first, `first_address = "172.20.0.0/16"`, "has no room"},
		"too few addresses":  {first, `first_address = "172.20.255.156/16"`, "has no room"},
		"holds the gateway":  {`gateway = "172.20.0.1"`, `gateway = "172.20.8.0"`, "network.gateway: 172.20.8.0 is one of the addresses"},
		"gateway elsewhere":  {`gateway = "172.20.0.1"`, `gateway = "172.21.0.1"`, "network.gateway: 172.21.0.1 is not in the network"},
		"no gateway":         {`gateway = "172.20.0.1"`, ``, "network.gateway"},
		"no nameserver":      {`nameservers = ["172.20.0.1"]`, ``, "network.nameservers is required"},
		"holds a nameserver": {`nameservers = ["172.20.0.1"]`, `nameservers = ["172.20.7.250"]`, "network.nameservers: 172.20.7.250 is one"},
		"bad search domain":  {`"corp.example.com"`, `"corp example"`, "network.search"},
		"bad route":          {`"172.21.0.0/16"`, `"172.21.0.1/16"`, "network.routes"},
		"route elsewhere":    {`"172.20.0.85"`, `"10.9.0.85"`, "network.routes[0].via"},
		"no first address":   {first, ``, "network.first_address is required"},
		"snippet method":     {"[network]", "[cloud_init]\nmethod = \"snippet\"\n[network]", "requires cloud_init.method"},
	} {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(static, tc.from) {
				t.Fatalf("the test configuration lacks %q", tc.from)
			}
			_, err := Parse([]byte(strings.Replace(static, tc.from, tc.to, 1)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
	// The last address before the broadcast address is allowed.
	if _, err := Parse([]byte(strings.Replace(static, first, `first_address = "172.20.255.155/16"`, 1))); err != nil {
		t.Fatalf("a range that just fits: %v", err)
	}
}
