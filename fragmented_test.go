package taglib_test

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.senan.xyz/taglib"
)

// Every fragment of an MP4 names where it begins: tags before them move all, not
// the first alone.
func TestFragmentedMP4(t *testing.T) {
	data, err := os.ReadFile("testdata/eg-fragmented.m4a")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "x.m4a")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := taglib.WriteTags(path, map[string][]string{taglib.Comment: {strings.Repeat("Wet and dark. ", 1000)}}, 0); err != nil {
		t.Fatal(err)
	}
	if data, err = os.ReadFile(path); err != nil {
		t.Fatal(err)
	}

	fragments := 0
	for at := 0; at < len(data); at += int(binary.BigEndian.Uint32(data[at:])) {
		if string(data[at+4:at+8]) != "moof" {
			continue
		}
		fragments++
		// tfhd: name, version and flags, track, base data offset
		tfhd := at + strings.Index(string(data[at:]), "tfhd")
		if base := binary.BigEndian.Uint64(data[tfhd+12:]); data[tfhd+7]&1 == 0 || base != uint64(at) {
			t.Errorf("fragment %d at %d says %d", fragments, at, base)
		}
	}
	if fragments < 2 {
		t.Errorf("%d fragments", fragments)
	}
}
