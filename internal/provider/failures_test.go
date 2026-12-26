// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package provider

import (
	"context"
	"strings"
	"testing"

	commonParams "github.com/cloudbase/garm-provider-common/params"

	"github.com/BlueRival/garm-proxmox-ve/internal/pvefake"
)

// failOne runs op again and again, each time in a new environment made by
// prepare, and makes another one of its requests fail each time. It ends when
// op sends fewer requests than that.
func failOne(t *testing.T, prepare func(t *testing.T) *env, op func(e *env) error, check func(t *testing.T, e *env, err error)) {
	t.Helper()
	for failing, more := 1, true; more; failing++ {
		e := prepare(t)
		seen, request := 0, ""
		e.srv.RequestHook = func(r string) bool {
			seen++
			if seen == failing {
				request = r
			}
			return seen == failing
		}
		err := op(e)
		e.srv.RequestHook = nil
		more = seen >= failing
		t.Run(request, func(t *testing.T) { check(t, e, err) })
		e.srv.Close()
	}
}

func TestCreateInstanceLeavesNothingBehind(t *testing.T) {
	ctx := context.Background()
	var before []int
	var inst commonParams.ProviderInstance
	failOne(t, func(t *testing.T) *env {
		e := newEnv(t, "")
		before = e.srv.VMIDs()
		return e
	}, func(e *env) (err error) {
		inst, err = e.provider(t, nil).CreateInstance(ctx, bootstrap("runner-1"))
		return err
	}, func(t *testing.T, e *env, err error) {
		if err != nil {
			t.Fatalf("GARM reads the output only when the provider succeeds: %v", err)
		}
		_, exists := e.vmNamed("runner-1")
		if inst.Status == commonParams.InstanceRunning {
			if !exists {
				t.Fatal("the runner is reported as running, but there is no VM")
			}
			return
		}
		if len(inst.ProviderFault) == 0 {
			t.Error("the failure has no reason")
		}
		if exists || len(e.srv.VMIDs()) != len(before) || len(e.srv.Volumes()) != 0 {
			t.Fatalf("left behind: VMs %v (before: %v), volumes %v", e.srv.VMIDs(), before, e.srv.Volumes())
		}
	})
}

func TestDeleteInstanceCanBeRepeated(t *testing.T) {
	ctx := context.Background()
	failOne(t, func(t *testing.T) *env {
		e := newEnv(t, "")
		if inst, err := e.provider(t, nil).CreateInstance(ctx, bootstrap("runner-1")); err != nil || inst.Status != commonParams.InstanceRunning {
			t.Fatalf("CreateInstance = %+v, %v", inst, err)
		}
		return e
	}, func(e *env) error {
		return e.provider(t, nil).DeleteInstance(ctx, "runner-1")
	}, func(t *testing.T, e *env, err error) {
		if err != nil {
			err = e.provider(t, nil).DeleteInstance(ctx, "runner-1")
		}
		if err != nil {
			t.Fatalf("the second delete failed: %v", err)
		}
		if vm, ok := e.vmNamed("runner-1"); ok {
			t.Fatalf("DeleteInstance reported success, but the VM is there: %+v", vm)
		}
	})
}

// The other commands change nothing when they fail, so that GARM can call them
// again.
func TestCommandsReportAFailedRequest(t *testing.T) {
	ctx := context.Background()
	for name, op := range map[string]func(p *Provider) error{
		"get": func(p *Provider) error { _, err := p.GetInstance(ctx, "runner-1"); return err },
		"list": func(p *Provider) error {
			list, err := p.ListInstances(ctx, "")
			if err == nil && len(list) != 1 {
				t.Errorf("ListInstances = %+v", list)
			}
			return err
		},
		"stop":     func(p *Provider) error { return p.Stop(ctx, "runner-1", true) },
		"shutdown": func(p *Provider) error { return p.Stop(ctx, "runner-1", false) },
		"start":    func(p *Provider) error { return p.Start(ctx, "runner-1") },
	} {
		t.Run(name, func(t *testing.T) {
			failOne(t, func(t *testing.T) *env {
				e := newEnv(t, "")
				p := e.provider(t, nil)
				if _, err := p.CreateInstance(ctx, bootstrap("runner-1")); err != nil {
					t.Fatal(err)
				}
				if name == "start" {
					if err := p.Stop(ctx, "runner-1", true); err != nil {
						t.Fatal(err)
					}
				}
				return e
			}, func(e *env) error {
				return op(e.provider(t, nil))
			}, func(t *testing.T, e *env, err error) {
				if err == nil {
					return
				}
				if err := op(e.provider(t, nil)); err != nil {
					t.Fatalf("the second try failed: %v", err)
				}
			})
		})
	}
}

// A clone that Proxmox leaves behind when its task fails is removed, but only
// when it is this runner.
func TestFailedCloneIsRemoved(t *testing.T) {
	for name, description := range map[string]string{"own": "", "someone else's": "made by hand"} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t, "")
			p := e.provider(t, nil)
			failed := false
			e.srv.AfterRequest = func(request string, vms map[int]*pvefake.VM) {
				vm := vms[7000]
				if vm == nil || failed {
					return
				}
				failed = true
				if description != "" {
					vm.Config["description"] = description
				}
			}
			e.srv.RequestHook = func(request string) bool { return failed && strings.Contains(request, ":qmclone:") }
			inst, err := p.CreateInstance(context.Background(), bootstrap("runner-1"))
			if err != nil || inst.Status != commonParams.InstanceError {
				t.Fatalf("CreateInstance = %+v, %v", inst, err)
			}
			if _, exists := e.vmNamed("runner-1"); exists != (description != "") {
				t.Fatalf("the VM exists: %v", exists)
			}
		})
	}
}
