//go:build unix

package taglib

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"syscall"
)

const writableByOthers = 0o022

// ownDir makes dir for this user alone, or makes sure it is. The compiled code in it
// is run: in a shared temporary folder another user may have made it first.
func ownDir(dir string) error {
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}

	// Lstat, as a link may lead to a folder of ours that others fill.
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || int(stat.Uid) != os.Getuid() || info.Mode().Perm()&writableByOthers != 0 {
		return fmt.Errorf("%s is not a folder of this user alone", dir)
	}
	return nil
}
