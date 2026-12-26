// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package setup

import (
	"strings"
	"testing"
)

// Each run of init has another one of its requests fail. The temporary root
// token must be gone after every run, and a second run must finish the work.
func TestInitCanBeRepeatedAfterAnyFailure(t *testing.T) {
	for failing, more := 1, true; more; failing++ {
		tb := newTestbed(t)
		seen, request := 0, ""
		tb.srv.RequestHook = func(r string) bool {
			seen++
			if seen == failing {
				request = r
			}
			return seen == failing
		}
		first := tb.run(tb.options(), tb.env("", false))
		more = seen >= failing
		tb.srv.RequestHook = nil
		t.Run(request, func(t *testing.T) {
			for _, call := range tb.pveum {
				if call[3] == "add" && tb.srv.HasToken("root@pam!"+call[5]) {
					t.Error("the temporary root token is still there")
				}
			}
			tb.noSecretLeak("22222222-2222-2222-2222-222222222222")
			if err := tb.run(tb.options(), tb.env("", false)); err != nil {
				t.Fatalf("the first run ended with: %v\nthe second run: %v", first, err)
			}
			templates := 0
			for _, id := range tb.srv.VMIDs() {
				vm, _ := tb.srv.GetVM(id)
				if vm.Config["tags"] != templateTag {
					continue
				}
				templates++
				if !vm.Template || vm.Config["name"] != "garm-debian-13" {
					t.Errorf("left behind: VM %d, %v", id, vm.Config)
				}
			}
			if templates != 1 {
				t.Errorf("%d templates, want 1", templates)
			}
			for _, volume := range tb.srv.Volumes() {
				if strings.HasPrefix(volume, DefaultISOStorage) && !strings.Contains(tb.stderr.String(), "could not remove "+volume) {
					t.Errorf("left behind without a warning: %s", volume)
				}
			}
		})
		tb.srv.Close()
		tb.images.Close()
	}
}
