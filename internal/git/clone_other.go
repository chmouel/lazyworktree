//go:build !linux && !darwin

package git

import "os"

func cloneFile(_ *os.File, _ string) error { return os.ErrInvalid }
