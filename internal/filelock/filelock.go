// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

// Package filelock lets processes on one machine take turns.
package filelock

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
)

// Acquire waits for the lock on the file at path, and creates the file when
// it is missing. The returned function releases the lock. The kernel releases
// it too when the process ends, so a killed process never leaves it behind.
func Acquire(ctx context.Context, path string) (release func() error, err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("opening the lock file: %w", err)
	}
	locked := make(chan error, 1)
	go func() { locked <- flock(f) }()
	select {
	case err := <-locked:
		if err != nil {
			return nil, errors.Join(fmt.Errorf("locking %s: %w", path, err), f.Close())
		}
		return f.Close, nil
	case <-ctx.Done():
		// Closing the file once the wait ends gives the lock back.
		go func() {
			_ = errors.Join(<-locked, f.Close())
		}()
		return nil, fmt.Errorf("waiting for the lock on %s: %w", path, ctx.Err())
	}
}

func flock(f *os.File) error {
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if !errors.Is(err, syscall.EINTR) {
			return err
		}
	}
}
