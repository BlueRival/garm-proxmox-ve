// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package cloudinit

import (
	"encoding/json"
	"strings"
)

// Card holds the network settings of the only network card of a VM.
type Card struct {
	MAC string
	// Address is a static address with its prefix length. Without it the card
	// uses DHCP, and the other settings are ignored.
	Address     string
	Gateway     string
	Nameservers []string
	Search      []string
	Routes      []Route
}

// Route sends the traffic for one network to its own gateway.
type Route struct {
	To  string `json:"to"`
	Via string `json:"via"`
}

type ethernet struct {
	Match          map[string]string   `json:"match"`
	DHCP4          bool                `json:"dhcp4"`
	DHCP6          bool                `json:"dhcp6"`
	DHCPIdentifier string              `json:"dhcp-identifier,omitempty"`
	Addresses      []string            `json:"addresses,omitempty"`
	Nameservers    map[string][]string `json:"nameservers,omitempty"`
	Routes         []Route             `json:"routes,omitempty"`
}

// NetworkConfig returns the network-config document (version 2) for a card.
// With DHCP the MAC address is also the client ID: the default is new for each
// clone, and a DHCP server keeps one address reserved for each client ID.
func NetworkConfig(c Card) (string, error) {
	e := ethernet{Match: map[string]string{"macaddress": strings.ToLower(c.MAC)}}
	if c.Address == "" {
		e.DHCP4, e.DHCP6, e.DHCPIdentifier = true, true, "mac"
	} else {
		e.Addresses = []string{c.Address}
		e.Nameservers = map[string][]string{"addresses": c.Nameservers}
		if len(c.Search) > 0 {
			e.Nameservers["search"] = c.Search
		}
		e.Routes = append([]Route{{To: "0.0.0.0/0", Via: c.Gateway}}, c.Routes...)
	}
	// JSON is also YAML, which is what cloud-init reads.
	b, err := json.MarshalIndent(map[string]any{
		"version":   2,
		"ethernets": map[string]ethernet{"runner": e},
	}, "", "  ")
	return string(b) + "\n", err
}
