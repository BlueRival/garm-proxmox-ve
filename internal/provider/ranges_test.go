// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package provider

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	commonParams "github.com/cloudbase/garm-provider-common/params"

	"github.com/BlueRival/garm-proxmox-ve/internal/config"
)

func TestVMIDRanges(t *testing.T) {
	e := newEnv(t, "")
	e.cfg.VM.Ranges = map[string]config.VMIDRange{"a": {7000, 7001}, "b": {7010, 7019}}
	p := e.provider(t, nil)
	ctx := context.Background()
	for _, tc := range []struct {
		name, vmidRange string
		want            int // 0 means that no VMID is left
	}{
		{"garm-a1", "a", 7000},
		{"garm-b1", "b", 7010},
		{"garm-a2", "a", 7001},
		{"garm-a3", "a", 0},
		{"garm-none", "", 7002},
	} {
		b := bootstrap(tc.name)
		if tc.vmidRange != "" {
			b.ExtraSpecs = json.RawMessage(`{"vmid_range": "` + tc.vmidRange + `"}`)
		}
		inst, err := p.CreateInstance(ctx, b)
		if err != nil {
			t.Fatal(err)
		}
		if tc.want == 0 {
			if inst.Status != commonParams.InstanceError || !strings.Contains(string(inst.ProviderFault), "no free VMID") {
				t.Errorf("%s: status %s, fault %q", tc.name, inst.Status, inst.ProviderFault)
			}
			continue
		}
		if got := e.vmidOf(t, tc.name); got != tc.want {
			t.Errorf("%s has VMID %d, want %d", tc.name, got, tc.want)
		}
	}
	// Deletion gets no extra specs, and still finds the VM in any range, and only that one.
	if err := p.DeleteInstance(ctx, "garm-b1"); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.vmNamed("garm-b1"); ok {
		t.Error("garm-b1 is still there")
	}
	for _, name := range []string{"garm-a1", "garm-a2", "garm-none"} {
		if _, ok := e.vmNamed(name); !ok {
			t.Errorf("%s is gone", name)
		}
	}
	e.assertUntouched(t)
}

func TestUnknownVMIDRange(t *testing.T) {
	p := newEnv(t, "").provider(t, nil)
	err := p.ValidatePoolInfo(context.Background(), "", "", "", `{"vmid_range": "nope"}`)
	if err == nil || !strings.Contains(err.Error(), `no range "nope"`) {
		t.Fatalf("error = %v", err)
	}
}
