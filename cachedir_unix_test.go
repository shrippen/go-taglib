//go:build unix

package taglib

import (
	"os"
	"path/filepath"
	"testing"
)

// Compiled code is kept only in a folder nobody else can write to.
func TestCacheOnlyInOwnDir(t *testing.T) {
	for name, c := range map[string]struct {
		prepare func(dir string) error
		kept    bool
	}{
		"new":       {func(string) error { return nil }, true},
		"ours":      {func(dir string) error { return os.Mkdir(dir, 0o755) }, true},
		"for all":   {func(dir string) error { return madeFor(dir, 0o777) }, false},
		"for group": {func(dir string) error { return madeFor(dir, 0o770) }, false},
		"link": {func(dir string) error {
			if err := os.Mkdir(dir+"-other", 0o755); err != nil {
				return err
			}
			return os.Symlink(dir+"-other", dir)
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "cache")
			if err := c.prepare(dir); err != nil {
				t.Fatal(err)
			}
			made, err := newRuntime(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer made.Runtime.Close(t.Context())

			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if kept := len(entries) > 0; kept != c.kept {
				t.Errorf("kept %v, want %v", kept, c.kept)
			}
		})
	}
}

func madeFor(dir string, mode os.FileMode) error {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}
	return os.Chmod(dir, mode)
}
