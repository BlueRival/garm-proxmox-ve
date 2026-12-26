// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package provider

import (
	"strings"
	"testing"
)

// The values come from Proxmox, and other tools write them too.
func FuzzPropertyString(f *testing.F) {
	for _, seed := range []string{
		"", ",", "=", "virtio=BC:24:11:00:00:01,bridge=vmbr0,firewall=1", "model=virtio,macaddr=BC:24:11:00:00:01",
		"local-lvm:vm-1-disk-0,size=32G", "none,media=cdrom", "a=1,a=2",
		"size=10000000000000000000", "size=NaN", "size=9000000000T",
	} {
		f.Add(seed, "3")
	}
	f.Fuzz(func(t *testing.T, value, option string) {
		if option == "" || strings.ContainsAny(option, ",=") {
			t.Skip()
		}
		set := setProperty(value, "size", option)
		if got, ok := property(set, "size"); !ok || got != option {
			t.Errorf("setProperty(%q) = %q: size is %q", value, set, got)
		}
		if again := setProperty(set, "size", option); again != set {
			t.Errorf("setting it twice changes %q to %q", set, again)
		}
		if removed := setProperty(set, "size", ""); strings.Contains(","+removed, ",size=") {
			t.Errorf("setProperty(%q) kept the size: %q", set, removed)
		}
		if size, err := diskSizeBytes(value); err == nil && size < 0 {
			t.Errorf("diskSizeBytes(%q) = %d", value, size)
		}
	})
}
