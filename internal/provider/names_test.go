package provider

import (
	"context"
	"testing"

	"github.com/BlueRival/garm-proxmox-ve/internal/pvefake"
)

// addUnpublished adds a runner whose name the guest list does not know yet: it
// says "VM <number>", as Proxmox does right after a clone.
func (e *env) addUnpublished(p *Provider, vmid int, name string) {
	e.addRunner(p, vmid, "")
	e.srv.SetVM(vmid, func(vm *pvefake.VM) { vm.Config["name"] = name })
}

func TestListReportsTheRealNameOfANewVM(t *testing.T) {
	e := newEnv(t, "")
	p := e.provider(t, nil)
	e.addUnpublished(p, 7010, "garm-new")

	list, err := p.ListInstances(context.Background(), "")
	if err != nil || len(list) != 1 || list[0].Name != "garm-new" || list[0].ProviderID != "garm-new" {
		t.Fatalf("ListInstances = %+v, %v", list, err)
	}
	if inst, err := p.GetInstance(context.Background(), "garm-new"); err != nil || inst.Name != "garm-new" {
		t.Fatalf("GetInstance = %+v, %v", inst, err)
	}
}

func TestListLeavesOutAVMWithoutAName(t *testing.T) {
	e := newEnv(t, "")
	p := e.provider(t, nil)
	e.addRunner(p, 7010, "")

	list, err := p.ListInstances(context.Background(), "")
	if err != nil || len(list) != 0 {
		t.Fatalf("ListInstances = %+v, %v", list, err)
	}
}

func TestDeleteKnowsANewVMByItsRealNameOnly(t *testing.T) {
	e := newEnv(t, "")
	p := e.provider(t, nil)
	e.addUnpublished(p, 7010, "garm-new")

	if err := p.DeleteInstance(context.Background(), "VM 7010"); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.vmNamed("garm-new"); !ok {
		t.Fatal("deleted by its placeholder name")
	}
	if err := p.DeleteInstance(context.Background(), "garm-new"); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.vmNamed("garm-new"); ok {
		t.Fatal("not deleted by its real name")
	}
}

func TestRemoveAllDeletesANewVM(t *testing.T) {
	e := newEnv(t, "")
	p := e.provider(t, nil)
	e.addUnpublished(p, 7010, "garm-new")

	if err := p.RemoveAllInstances(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.vmNamed("garm-new"); ok {
		t.Fatal("the VM is still there")
	}
	e.assertUntouched(t)
}
