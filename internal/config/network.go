// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package config

import (
	"encoding/binary"
	"fmt"
	"net/netip"
)

// Network holds the static IPv4 settings of the runner VMs. Without
// FirstAddress the VMs use DHCP.
type Network struct {
	// FirstAddress is the address of the VM with number vm.vmid_min, with the
	// prefix length of the network. Each next number has the next address.
	FirstAddress string   `toml:"first_address" json:"first_address,omitempty" jsonschema:"description=IPv4 address of the VM with number vmid_min and the prefix length of the network (10.0.7.1/16). Each next number has the next address. Empty means DHCP."`
	Gateway      string   `toml:"gateway" json:"gateway,omitempty" jsonschema:"description=IPv4 address of the default gateway."`
	Nameservers  []string `toml:"nameservers" json:"nameservers,omitempty" jsonschema:"description=Addresses of the DNS servers."`
	Search       []string `toml:"search" json:"search,omitempty" jsonschema:"description=DNS search domains."`
	Routes       []Route  `toml:"routes" json:"routes,omitempty" jsonschema:"description=Routes besides the default one."`
}

// Route sends the traffic for one network to its own gateway.
type Route struct {
	To  string `toml:"to" json:"to" jsonschema:"required,description=Network the route is for (172.21.0.0/16)."`
	Via string `toml:"via" json:"via" jsonschema:"required,description=Address of the gateway to that network."`
}

// Static reports whether the runner VMs have static addresses.
func (n Network) Static() bool { return n.FirstAddress != "" }

// Address returns the address, with its prefix length, of a VM. Call it only
// with a valid configuration, static addresses, and a VMID in the range.
func (c *Config) Address(vmid int) netip.Prefix {
	first := netip.MustParsePrefix(c.Network.FirstAddress)
	return netip.PrefixFrom(addressAfter(first.Addr(), vmid-c.VM.VMIDMin), first.Bits())
}

func addressAfter(a netip.Addr, n int) netip.Addr {
	b := a.As4()
	binary.BigEndian.PutUint32(b[:], binary.BigEndian.Uint32(b[:])+uint32(n)) // validateNetwork bounds n
	return netip.AddrFrom4(b)
}

// validateNetwork calls add for each problem of the [network] settings.
func (c *Config) validateNetwork(add func(format string, args ...any)) {
	n := c.Network
	if !n.Static() {
		if n.Gateway != "" || len(n.Nameservers) > 0 || len(n.Search) > 0 || len(n.Routes) > 0 {
			add("network.first_address is required with the other network settings")
		}
		return
	}
	if c.CloudInit.Method != CloudInitISO {
		add("network.first_address requires cloud_init.method %q", CloudInitISO)
	}
	first, err := netip.ParsePrefix(n.FirstAddress)
	if err != nil || !first.Addr().Is4() || first.Bits() > 30 {
		add("network.first_address must be an IPv4 address with a prefix length of at most 30, such as 10.0.7.1/16")
		return
	}
	network := first.Masked()
	size := int64(1) << (32 - first.Bits())
	offset := int64(binary.BigEndian.Uint32(first.Addr().AsSlice())) - int64(binary.BigEndian.Uint32(network.Addr().AsSlice()))
	count := int64(c.VM.VMIDMax) - int64(c.VM.VMIDMin) + 1
	if count < 1 {
		return // reported with the VMID range
	}
	// The first address of a network names it, and the last one is broadcast.
	if offset < 1 || offset+count > size-1 {
		add("network.first_address: %s has no room for the %d addresses of vm.vmid_min to vm.vmid_max from %s", network, count, first.Addr())
		return
	}
	last := addressAfter(first.Addr(), int(count-1))
	inRange := func(a netip.Addr) bool { return a.Compare(first.Addr()) >= 0 && a.Compare(last) <= 0 }
	// neighbor checks the address of a machine that the VMs talk to directly.
	neighbor := func(key, value string) {
		a, err := netip.ParseAddr(value)
		switch {
		case err != nil || !a.Is4():
			add("%s: %q is not an IPv4 address", key, value)
		case !network.Contains(a):
			add("%s: %s is not in the network %s", key, a, network)
		case inRange(a):
			add("%s: %s is one of the addresses of the runner VMs, %s to %s", key, a, first.Addr(), last)
		}
	}
	neighbor("network.gateway", n.Gateway)
	if len(n.Nameservers) == 0 {
		add("network.nameservers is required with network.first_address")
	}
	for _, s := range n.Nameservers {
		if a, err := netip.ParseAddr(s); err != nil {
			add("network.nameservers: %q is not an IP address", s)
		} else if a.Is4() && inRange(a) {
			add("network.nameservers: %s is one of the addresses of the runner VMs, %s to %s", a, first.Addr(), last)
		}
	}
	for _, s := range n.Search {
		if !identRe.MatchString(s) {
			add("network.search: invalid domain %q", s)
		}
	}
	for i, r := range n.Routes {
		if to, err := netip.ParsePrefix(r.To); err != nil || !to.Addr().Is4() || to != to.Masked() {
			add("network.routes: %q is not an IPv4 network, such as 172.21.0.0/16", r.To)
		}
		neighbor(fmt.Sprintf("network.routes[%d].via", i), r.Via)
	}
}
