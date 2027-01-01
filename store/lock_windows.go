package store

import (
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// openLock makes the file lock and opens it so that nobody else can write to it,
// until it is closed or the process ends. Nobody can delete it either, since
// FILE_SHARE_DELETE is not given (D112). Root shares what it opens.
func openLock(root *os.Root) (io.Closer, error) {
	path := filepath.Join(root.Name(), "lock")
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}
