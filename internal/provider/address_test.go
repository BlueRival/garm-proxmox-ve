// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"reflect"
	"strings"
	"testing"

	"github.com/BlueRival/garm-proxmox-ve/internal/cloudinit"
)

func TestMACAddress(t *testing.T) {
	const host = "https://pve1.example.lan:8006"
	mac := macAddress(host, 7000)
	hw, err := net.ParseMAC(mac)
	if err != nil {
		t.Fatal(err)
	}
	if hw[0]&0x01 != 0 || hw[0]&0x02 == 0 {
		t.Fatalf("%s is not a unicast, locally administered address", mac)
	}
	if again := macAddress(host, 7000); again != mac {
		t.Fatalf("the same VM number gives %s, then %s", mac, again)
	}
	if other := macAddress(host, 7001); other == mac {
		t.Fatalf("two VM numbers share %s", mac)
	}
	if other := macAddress("https://pve2.example.lan:8006", 7000); other == mac {
		t.Fatalf("two hosts share %s", mac)
	}
}

func TestNetConfig(t *testing.T) {
	const mac = "02:00:00:00:00:01"
	for name, tc := range map[string]struct {
		current, bridge string
		vlan            int
		want            string
	}{
		"template card":     {"virtio=BC:24:11:AA:BB:CC,bridge=vmbr1,tag=30", "", 0, "virtio=" + mac + ",bridge=vmbr1,tag=30"},
		"other bridge":      {"virtio=BC:24:11:AA:BB:CC,bridge=vmbr1,tag=30", "vmbr0", 0, "virtio=" + mac + ",bridge=vmbr0"},
		"other VLAN":        {"e1000=BC:24:11:AA:BB:CC,bridge=vmbr1", "", 42, "e1000=" + mac + ",bridge=vmbr1,tag=42"},
		"long form":         {"model=virtio,macaddr=BC:24:11:AA:BB:CC,bridge=vmbr1", "", 0, "model=virtio,macaddr=" + mac + ",bridge=vmbr1"},
		"no card, a bridge": {"", "vmbr0", 0, "virtio=" + mac + ",bridge=vmbr0"},
		"no card":           {"", "", 0, ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got := netConfig(tc.current, mac, tc.bridge, tc.vlan, tc.bridge != ""); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A DHCP server reserves one address for each MAC address and client ID it
// sees, for as long as a lease lasts.
func TestRunnersInARowUseOneAddress(t *testing.T) {
	e := newEnv(t, "")
	p := e.provider(t, nil)
	ctx := context.Background()
	cards := map[string]bool{}
	for _, name := range []string{"garm-a", "garm-b", "garm-c"} {
		if _, err := p.CreateInstance(ctx, bootstrap(name)); err != nil {
			t.Fatal(err)
		}
		vm, ok := e.vmNamed(name)
		if !ok {
			t.Fatalf("%s was not made", name)
		}
		if vm.VMID != e.cfg.VM.VMIDMin {
			t.Errorf("%s has VM number %d, want the lowest free one, %d", name, vm.VMID, e.cfg.VM.VMIDMin)
		}
		card, _, _ := strings.Cut(vm.Config["net0"], ",")
		cards[card] = true

		iso, ok := e.srv.Volume("local:iso/" + name + "-cidata.iso")
		if !ok {
			t.Fatal("the ISO was not uploaded")
		}
		_, mac, _ := strings.Cut(card, "=")
		checkNetwork(t, iso, `{"version": 2, "ethernets": {"runner": {
			"match": {"macaddress": "`+strings.ToLower(mac)+`"},
			"dhcp4": true, "dhcp6": true, "dhcp-identifier": "mac"}}}`)
		if err := p.DeleteInstance(ctx, name); err != nil {
			t.Fatal(err)
		}
	}
	if len(cards) != 1 {
		t.Fatalf("three runners in a row used %d MAC addresses: %v", len(cards), cards)
	}
}

func TestStaticAddress(t *testing.T) {
	e := newEnv(t, `
[network]
first_address = "172.20.7.1/16"
gateway = "172.20.0.1"
nameservers = ["172.20.0.1"]
search = ["corp.example.com"]
routes = [{ to = "172.21.0.0/16", via = "172.20.0.85" }]
`)
	p := e.provider(t, nil)
	for _, name := range []string{"garm-a", "garm-b"} {
		if _, err := p.CreateInstance(context.Background(), bootstrap(name)); err != nil {
			t.Fatal(err)
		}
		vm, _ := e.vmNamed(name)
		address := fmt.Sprintf("172.20.7.%d/16", vm.VMID-e.cfg.VM.VMIDMin+1)
		iso, ok := e.srv.Volume("local:iso/" + name + "-cidata.iso")
		if !ok {
			t.Fatal("the ISO was not uploaded")
		}
		mac := strings.ToLower(macAddress(e.cfg.Proxmox.APIURL, vm.VMID))
		checkNetwork(t, iso, `{"version": 2, "ethernets": {"runner": {
			"match": {"macaddress": "`+mac+`"},
			"dhcp4": false, "dhcp6": false,
			"addresses": ["`+address+`"],
			"nameservers": {"addresses": ["172.20.0.1"], "search": ["corp.example.com"]},
			"routes": [{"to": "0.0.0.0/0", "via": "172.20.0.1"}, {"to": "172.21.0.0/16", "via": "172.20.0.85"}]}}}`)
	}
}

func checkNetwork(t *testing.T, iso []byte, want string) {
	t.Helper()
	got, err := cloudinit.ReadISOFile(iso, "network-config")
	if err != nil {
		t.Fatal(err)
	}
	var g, w any
	if err := errors.Join(json.Unmarshal(got, &g), json.Unmarshal([]byte(want), &w)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Fatalf("network configuration:\n%s\nwant:\n%s", got, want)
	}
}
