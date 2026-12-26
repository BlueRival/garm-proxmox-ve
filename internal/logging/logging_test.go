// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "provider.log")
	log, closeLog, err := New("info", file)
	if err != nil {
		t.Fatal(err)
	}
	a := ProxmoxAdapter{Logger: log}
	a.Debugf("body with a secret %s", "s3cr3t")
	a.Infof("info %d", 1)
	a.Warnf("warning %d", 2)
	a.Errorf("error %d", 3)
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"info 1", "warning 2", "error 3"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("no %q in:\n%s", want, data)
		}
	}
	if strings.Contains(string(data), "s3cr3t") {
		t.Error("the log holds the body of a request")
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode of the log file = %v, %v", info.Mode(), err)
	}
}

func TestWrongLogSettings(t *testing.T) {
	if _, _, err := New("loud", ""); err == nil {
		t.Error("no error for an unknown level")
	}
	if _, _, err := New("info", filepath.Join(t.TempDir(), "missing", "file")); err == nil {
		t.Error("no error for a file that cannot be made")
	}
}
