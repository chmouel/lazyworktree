package git

import (
	"os"

	"golang.org/x/sys/unix"
)

func cloneFile(source *os.File, dest string) error {
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) //nolint: gosec
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return unix.IoctlFileClone(int(f.Fd()), int(source.Fd()))
}
