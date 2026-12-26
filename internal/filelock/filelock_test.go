// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package filelock

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestAcquireExcludesOthersUntilReleased(t *testing.T) {
	path := filepath.Join(t.TempDir(), "host.lock")
	release, err := Acquire(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Acquire(canceled, path); !errors.Is(err, context.Canceled) {
		t.Fatalf("second Acquire: error = %v, want %v", err, context.Canceled)
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
	release, err = Acquire(context.Background(), path)
	if err != nil {
		t.Fatalf("Acquire after the release: %v", err)
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
}

func TestAcquireReportsUnusablePath(t *testing.T) {
	if _, err := Acquire(context.Background(), filepath.Join(t.TempDir(), "missing", "host.lock")); err == nil {
		t.Fatal("no error for a folder that does not exist")
	}
}
