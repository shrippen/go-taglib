package taglib_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.senan.xyz/taglib"
)

// A tag takes TagLib many times its size: past a limit the file is refused,
// before it takes the memory of the machine.
func TestMemoryLimit(t *testing.T) {
	const large = 60 << 20

	data, err := os.ReadFile("testdata/eg.mp3")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "x.mp3")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	// A picture of that size is still written and read.
	image := bytes.Repeat([]byte("picture "), large/8)
	if err := taglib.WriteImage(path, image); err != nil {
		t.Fatalf("write picture: %v", err)
	}
	if got, err := taglib.ReadImage(path); err != nil || !bytes.Equal(got, image) {
		t.Errorf("read picture: %d bytes, %v", len(got), err)
	}

	if err := os.WriteFile(path, largeTitle(data, large), 0o600); err != nil {
		t.Fatal(err)
	}
	if tags, err := taglib.ReadTags(path); !errors.Is(err, taglib.ErrMemory) {
		t.Errorf("read a title without end: %d tags, %v", len(tags), err)
	}
	if err := taglib.WriteTags(path, map[string][]string{taglib.Title: {strings.Repeat("a", large)}}, 0); !errors.Is(err, taglib.ErrMemory) {
		t.Error("wrote a title without end")
	}

	// So is what does not even fit in before TagLib sees it.
	if err := taglib.WriteTags(path, map[string][]string{taglib.Title: {strings.Repeat("a", 10*large)}}, 0); !errors.Is(err, taglib.ErrMemory) {
		t.Error("wrote a title larger than the memory")
	}

	// The next file is read as ever.
	if _, err := taglib.ReadTags("testdata/eg.flac"); err != nil {
		t.Errorf("after that: %v", err)
	}
}

// Where the memory for one picture is just too small, TagLib says there is none:
// that must not come through. FLAC holds no picture of 16 MiB or more.
func TestPictureNotLost(t *testing.T) {
	for _, name := range []string{"eg.mp3", "eg.m4a", "eg.ogg"} {
		data, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		for size := 8 << 20; size <= 36<<20; size += 4 << 20 {
			path := filepath.Join(t.TempDir(), name)
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
			image := bytes.Repeat([]byte("picture "), size/8)
			if err := taglib.WriteImage(path, image); err != nil {
				t.Fatalf("%s: write %d bytes: %v", name, size, err)
			}
			if got, err := taglib.ReadImage(path); err != nil || !bytes.Equal(got, image) {
				t.Errorf("%s: read %d of %d bytes, %v", name, len(got), size, err)
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// largeTitle puts an ID3v2.4 tag with a title of n bytes before the sound.
func largeTitle(sound []byte, n int) []byte {
	size := func(n int) []byte {
		return []byte{byte(n >> 21 & 0x7f), byte(n >> 14 & 0x7f), byte(n >> 7 & 0x7f), byte(n & 0x7f)}
	}
	frame := append(append([]byte("TIT2"), size(n+1)...), 0, 0, 3)
	frame = append(frame, bytes.Repeat([]byte("a"), n)...)
	tag := append([]byte("ID3\x04\x00\x00"), size(len(frame))...)
	return append(append(tag, frame...), sound...)
}
