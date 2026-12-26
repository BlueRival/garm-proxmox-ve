// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package coderules

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	for name, tc := range map[string]struct{ code, want string }{
		"function calls itself":        {"func f() { if true { f() } }", "f calls itself"},
		"method calls itself":          {"type T struct{}\nfunc (t T) f() { t.f() }", "f calls itself"},
		"inside a function literal":    {"func f() { func() { f() }() }", "f calls itself"},
		"function of the same name":    {"type T struct{}\nfunc f() {}\nfunc (t T) f() { f() }", ""},
		"method of another value":      {"type T struct{ in *T }\nfunc (t T) f() { t.in.f() }", ""},
		"linter switched off":          {"var a = 1 //nolint:gosec // reason", "switches a linter off"},
		"linter named in a sentence":   {"// The word nolint is fine here.\nvar a = 1", ""},
		"declaration without a body":   {"func f()", ""},
		"receiver that has no name":    {"type T struct{}\nfunc (T) f() {}", ""},
		"call of a package or a value": {"func f() { g.f(); h()() }", ""},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Check("a.go", []byte("package a\n"+tc.code))
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" && len(got) > 0 || tc.want != "" && (len(got) != 1 || !strings.Contains(got[0], tc.want)) {
				t.Fatalf("Check = %v, want %q", got, tc.want)
			}
		})
	}
	if _, err := Check("a.go", []byte("not Go")); err == nil {
		t.Error("no error for a file that is not Go")
	}
}

func TestTheCodeKeepsTheRules(t *testing.T) {
	files := 0
	err := filepath.WalkDir("../..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".go" {
			return err
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files++
		found, err := Check(path, source)
		for _, f := range found {
			t.Error(f)
		}
		return err
	})
	if err != nil || files < 50 {
		t.Fatalf("read %d files, %v", files, err)
	}
}
