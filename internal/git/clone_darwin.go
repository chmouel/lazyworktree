package git

import (
	"os"

	"golang.org/x/sys/unix"
)

func cloneFile(source *os.File, dest string) error {
	if err := unix.Fclonefileat(int(source.Fd()), unix.AT_FDCWD, dest, unix.CLONE_NOOWNERCOPY); err != nil {
		return err
	}
	// Git does not copy local extended attributes into another checkout.
	if n, err := unix.Listxattr(dest, nil); err != nil || n != 0 {
		return os.ErrInvalid
	}
	return nil
}
