//go:build windows

package main

import (
	"fmt"
	"os"
	"syscall"
)

func acquireInstallerLock(path string) (*os.File, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE,
		0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, fmt.Errorf("cannot take the install lock (another installer may be running): %w", err)
	}
	return os.NewFile(uintptr(handle), path), nil
}
