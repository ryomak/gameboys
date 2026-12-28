package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestCommittedDataMatchesSource(t *testing.T) {
	const fontDir = "../../font"
	runes, glyphs, err := generate(filepath.Join(fontDir, "source"))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string][]byte{runesFile: runes, glyphsFile: glyphs} {
		got, err := os.ReadFile(filepath.Join(fontDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s が元データと一致しない。common/font で go generate を実行する", name)
		}
	}
}
