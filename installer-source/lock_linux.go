//go:build linux

package main

import (
	"fmt"
	"os"
	"syscall"
)

func acquireInstallerLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("cannot take the install lock (another installer may be running): %w", err)
	}
	return f, nil
}
