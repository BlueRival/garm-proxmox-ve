// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package provider

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	commonParams "github.com/cloudbase/garm-provider-common/params"

	"github.com/BlueRival/garm-proxmox-ve/internal/pvefake"
)

// The flavor small has 4096 MiB. newEnv adds one VM of this controller, which
// has the memory Proxmox gives by default and counts toward the limit.

// limitedEnv leaves room for roomMB more.
func limitedEnv(t *testing.T, roomMB int) *env {
	t.Helper()
	e := newEnv(t, "")
	e.cfg.VM.MaxMemoryMB = defaultMemoryMB + roomMB
	e.cfg.VM.LockFile = filepath.Join(t.TempDir(), "host.lock")
	return e
}

func TestMemoryLimit(t *testing.T) {
	e := limitedEnv(t, 8192)
	p := e.provider(t, nil)
	ctx := context.Background()
	for _, name := range []string{"garm-a", "garm-b"} {
		if inst, _ := p.CreateInstance(ctx, bootstrap(name)); inst.Status != commonParams.InstanceRunning {
			t.Fatalf("%s fits exactly, but: %s", name, inst.ProviderFault)
		}
	}
	inst, err := p.CreateInstance(ctx, bootstrap("garm-c"))
	if err != nil {
		t.Fatal(err)
	}
	want := "the host is full: the runner VMs have 8704 MiB, this one needs 4096 MiB, and vm.max_memory_mb is 8704"
	if inst.Status != commonParams.InstanceError || !strings.Contains(string(inst.ProviderFault), want) {
		t.Fatalf("status %s, fault %q, want %q", inst.Status, inst.ProviderFault, want)
	}
	if _, ok := e.vmNamed("garm-c"); ok {
		t.Fatal("a VM was made on a full host")
	}
	if err := p.DeleteInstance(ctx, "garm-a"); err != nil {
		t.Fatal(err)
	}
	if inst, _ := p.CreateInstance(ctx, bootstrap("garm-d")); inst.Status != commonParams.InstanceRunning {
		t.Fatalf("there is room again, but: %s", inst.ProviderFault)
	}
	e.assertUntouched(t)
}

func TestMemoryLimitUsesTemplateSizeWithoutFlavorSize(t *testing.T) {
	e := limitedEnv(t, defaultMemoryMB-1)
	b := bootstrap("garm-a")
	b.Flavor = "default"
	inst, _ := e.provider(t, nil).CreateInstance(context.Background(), b)
	if !strings.Contains(string(inst.ProviderFault), "this one needs 512 MiB") {
		t.Fatalf("status %s, fault %q", inst.Status, inst.ProviderFault)
	}
}

func TestMemoryLimitHoldsForCreationsAtOnce(t *testing.T) {
	const fits, creations = 2, 8
	e := limitedEnv(t, fits*4096)
	var wg sync.WaitGroup
	statuses := make([]commonParams.InstanceStatus, creations)
	for i := range statuses {
		// GARM starts one process for each creation.
		p := e.provider(t, nil)
		wg.Go(func() {
			inst, _ := p.CreateInstance(context.Background(), bootstrap(fmt.Sprintf("garm-%d", i)))
			statuses[i] = inst.Status
		})
	}
	wg.Wait()
	running := 0
	for _, s := range statuses {
		if s == commonParams.InstanceRunning {
			running++
		}
	}
	if running != fits {
		t.Fatalf("%d VMs were made, want %d: %v", running, fits, statuses)
	}
}

func TestCPUWeight(t *testing.T) {
	e := newEnv(t, "\n[flavors.background]\ncpu_units = 10\n")
	p := e.provider(t, nil)
	for flavor, want := range map[string]string{"background": "10", "small": ""} {
		b := bootstrap("garm-" + flavor)
		b.Flavor = flavor
		if _, err := p.CreateInstance(context.Background(), b); err != nil {
			t.Fatal(err)
		}
		if vm, _ := e.vmNamed(b.Name); vm.Config["cpuunits"] != want {
			t.Errorf("%s: cpuunits = %q, want %q", flavor, vm.Config["cpuunits"], want)
		}
	}
}

func TestSkipBackup(t *testing.T) {
	for _, skip := range []bool{true, false} {
		e := newEnv(t, "")
		e.cfg.VM.SkipBackup = skip
		e.srv.AddVM(pvefake.VM{VMID: 9001, Node: "pve1", Template: true, Config: map[string]string{
			"name":    "two-disks",
			"scsi0":   "VM-Thin:base-9001-disk-0,size=3G",
			"virtio1": "VM-Thin:base-9001-disk-1,backup=1,size=5G",
			"ide2":    "VM-Thin:vm-9001-cloudinit,media=cdrom",
			"boot":    "order=scsi0",
		}})
		b := bootstrap("garm-a")
		b.Image = "two-disks"
		inst, err := e.provider(t, nil).CreateInstance(context.Background(), b)
		if err != nil || inst.Status != commonParams.InstanceRunning {
			t.Fatalf("error %v, fault %s", err, inst.ProviderFault)
		}
		vm, _ := e.vmNamed("garm-a")
		for _, disk := range []string{"scsi0", "virtio1"} {
			if got := strings.Contains(vm.Config[disk], "backup=0"); got != skip {
				t.Errorf("skip_backup %v: %s = %q", skip, disk, vm.Config[disk])
			}
		}
		if !strings.Contains(vm.Config["scsi0"], "size=20G") {
			t.Errorf("the boot disk was not grown: %q", vm.Config["scsi0"])
		}
		if strings.Contains(vm.Config["ide2"], "backup") {
			t.Errorf("the cloud-init drive was changed: %q", vm.Config["ide2"])
		}
	}
}
