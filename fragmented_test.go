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

	var moofs []uint64
	for at := 0; at < len(data); at += int(binary.BigEndian.Uint32(data[at:])) {
		if string(data[at+4:at+8]) != "moof" {
			continue
		}
		moofs = append(moofs, uint64(at))
		// tfhd: name, version and flags, track, base data offset
		tfhd := at + strings.Index(string(data[at:]), "tfhd")
		if base := binary.BigEndian.Uint64(data[tfhd+12:]); data[tfhd+7]&1 == 0 || base != uint64(at) {
			t.Errorf("fragment %d at %d says %d", len(moofs), at, base)
		}
	}
	if len(moofs) < 2 {
		t.Errorf("%d fragments", len(moofs))
	}

	// The table at the end says where to seek to: 20 bytes from its name on, then
	// per entry time and offset with 8 bytes each and three numbers of one byte.
	table := strings.LastIndex(string(data), "tfra") + 20
	for i, at := range moofs {
		if says := binary.BigEndian.Uint64(data[table+i*19+8:]); says != at {
			t.Errorf("seek table: fragment %d is at %d, says %d", i+1, at, says)
		}
	}
}
