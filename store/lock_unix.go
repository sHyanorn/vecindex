//go:build !windows

package store

import (
	"errors"
	"io"
	"os"
	"syscall"
)

// locked is the directory and the file lock.
type locked [2]*os.File

func (l locked) Close() error { return errors.Join(l[0].Close(), l[1].Close()) }

// openLock locks the directory and the file lock, which it makes, until they are
// closed or the process ends. Somebody can delete lock, and the next process would
// make and lock another (D112). A file system that cannot lock a directory leaves it
// at lock, which earlier versions lock alone.
func openLock(root *os.Root) (io.Closer, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	if err := flock(dir); err == syscall.EWOULDBLOCK {
		dir.Close()
		return nil, err
	}
	f, err := root.OpenFile("lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err == nil {
		err = flock(f)
	}
	if err != nil {
		f.Close()
		dir.Close()
		return nil, err
	}
	return locked{dir, f}, nil
}

func flock(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}
