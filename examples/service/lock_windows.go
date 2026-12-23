package main

import (
	"fmt"
	"os"
	"syscall"
)

// openLog opens the log for this process alone, until it closes the file or
// ends: no other may open it to write.
func openLog(path string) (*os.File, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, fmt.Errorf("%s is in use by another process: %w", path, err)
	}
	return os.NewFile(uintptr(h), path), nil
}
