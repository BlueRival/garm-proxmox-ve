// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package provider

import (
	"context"
	"fmt"
	"sync"

	"github.com/BlueRival/garm-proxmox-ve/internal/filelock"
	"github.com/BlueRival/garm-proxmox-ve/internal/pve"
)

// defaultMemoryMB is what Proxmox gives a VM whose configuration names no
// memory.
const defaultMemoryMB = 512

// lockHost makes creations take turns while they check the memory limit.
// Without a limit it does nothing. The returned function may be called twice.
func (p *Provider) lockHost(ctx context.Context) (unlock func(), err error) {
	if p.cfg.VM.MaxMemoryMB == 0 {
		return func() {}, nil
	}
	release, err := filelock.Acquire(ctx, p.cfg.VM.LockFile)
	if err != nil {
		return nil, err
	}
	return sync.OnceFunc(func() {
		if err := release(); err != nil {
			p.log.Error("releasing the host lock failed", "error", err)
		}
	}), nil
}

// checkMemory fails when a new VM would pass vm.max_memory_mb. A size of 0
// means the size of the template.
func (p *Provider) checkMemory(ctx context.Context, guests []pve.Guest, plc placement, newMB int) error {
	limit := p.cfg.VM.MaxMemoryMB
	if limit == 0 {
		return nil
	}
	if newMB == 0 {
		mb, err := p.memoryOf(ctx, plc.srcNode, plc.srcVMID)
		if err != nil {
			return err
		}
		newMB = mb
	}
	used := 0
	for _, g := range guests {
		if g.Type != "qemu" || g.Template || !g.HasTag(p.controllerTag()) {
			continue
		}
		mb, err := p.memoryOf(ctx, g.Node, g.VMID)
		if pve.IsNotFound(err) {
			continue // deleted since the listing
		}
		if err != nil {
			return err
		}
		used += mb
	}
	if used+newMB > limit {
		return fmt.Errorf("the host is full: the runner VMs have %d MiB, this one needs %d MiB, and vm.max_memory_mb is %d", used, newMB, limit)
	}
	return nil
}

func (p *Provider) memoryOf(ctx context.Context, node string, vmid int) (int, error) {
	vm, err := p.api.VM(ctx, node, vmid)
	if err != nil {
		return 0, err
	}
	if vm.Config == nil || vm.Config.Memory == 0 {
		return defaultMemoryMB, nil
	}
	return int(vm.Config.Memory), nil
}
