// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package provider

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	proxmox "github.com/luthermonson/go-proxmox"
)

func TestDiskSizeBytes(t *testing.T) {
	for value, want := range map[string]int64{
		"a:b,size=512":                  512,
		"a:b,size=4K":                   4 << 10,
		"a:b,size=528M":                 528 << 20,
		"a:b,size=3G":                   3 << 30,
		"a:b,size=1.5T":                 3 << 39,
		"a:b":                           -1,
		"a:b,size=":                     -1,
		"a:b,size=bigG":                 -1,
		"a:b,size=-1G":                  -1,
		"a:b,size=NaN":                  -1,
		"a:b,size=10000000000000000000": -1,
		"a:b,size=9000000000T":          -1,
	} {
		got, err := diskSizeBytes(value)
		if (err != nil) != (want < 0) || err == nil && got != want {
			t.Errorf("diskSizeBytes(%q) = %d, %v, want %d", value, got, err, want)
		}
	}
}

func TestBootDisk(t *testing.T) {
	for name, tc := range map[string]struct{ cfg, want string }{
		"boot order":                   {`{"boot":"order=virtio0;scsi0","scsi0":"a:x,size=1G","virtio0":"a:y,size=1G"}`, "virtio0"},
		"order names a CD-ROM first":   {`{"boot":"order=ide2;scsi0","ide2":"a:x,media=cdrom","scsi0":"a:y,size=1G"}`, "scsi0"},
		"no order":                     {`{"sata0":"a:x,size=1G"}`, "sata0"},
		"only a CD-ROM and cloud-init": {`{"ide2":"a:x,media=cdrom","scsi0":"a:vm-1-cloudinit,media=cdrom"}`, ""},
	} {
		var cfg proxmox.VirtualMachineConfig
		if err := json.Unmarshal([]byte(tc.cfg), &cfg); err != nil {
			t.Fatal(err)
		}
		got, _, err := bootDisk(&cfg)
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Errorf("%s: bootDisk = %q, %v, want %q", name, got, err, tc.want)
		}
	}
}

func TestExtraSpecsLimits(t *testing.T) {
	for spec, want := range map[string]string{
		`{"cores":0}`:         "cores",
		`{"memory_mb":15}`:    "memory_mb",
		`{"disk_gb":0}`:       "disk_gb",
		`{"vlan":4095}`:       "vlan",
		`{"nodes":["a b"]}`:   "nodes",
		`{"bridge":"a b"}`:    "bridge",
		`{"cores":"many"}`:    "invalid extra_specs",
		`{"something":"new"}`: "",
	} {
		_, err := ParseExtraSpecs(json.RawMessage(spec))
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("ParseExtraSpecs(%s) = %v, want %q", spec, err, want)
		}
	}
	for value, want := range map[string]string{"": "", `{"a":1}`: `{"a":1}`, base64.StdEncoding.EncodeToString([]byte(`{"b":2}`)): `{"b":2}`} {
		if got, err := decodeEnvExtraSpecs(value); err != nil || string(got) != want {
			t.Errorf("decodeEnvExtraSpecs(%q) = %s, %v", value, got, err)
		}
	}
	if _, err := decodeEnvExtraSpecs("%%%"); err == nil {
		t.Error("no error for text that is neither JSON nor base64")
	}
}
