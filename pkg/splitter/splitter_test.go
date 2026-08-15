package splitter_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"ksplit/pkg/splitter"
)

func TestSplitCreatesPartsAndChecksums(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "sample.bin")
	data := bytes.Repeat([]byte{0x00, 0xff, 0x42, 0x17}, 700000)
	if err := os.WriteFile(source, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := splitter.Split(source, 1024*1024, nil); err != nil {
		t.Fatalf("Split() error = %v", err)
	}
	for index := 1; index <= 3; index++ {
		part := splitter.PartPath(source, index)
		if _, err := os.Stat(part); err != nil {
			t.Errorf("missing part %d: %v", index, err)
		}
		if _, err := os.Stat(splitter.ChecksumPath(part)); err != nil {
			t.Errorf("missing checksum %d: %v", index, err)
		}
	}
}

func TestSplitRejectsInvalidInput(t *testing.T) {
	if err := splitter.Split("missing", 0, nil); err == nil {
		t.Fatal("Split() accepted zero chunk size")
	}
	if err := splitter.Split("missing", 1024, nil); err == nil {
		t.Fatal("Split() accepted missing source")
	}
}

func TestSplitRejectsExistingArtifactBeforeWriting(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "sample.bin")
	if err := os.WriteFile(source, bytes.Repeat([]byte{1}, 2048), 0o644); err != nil {
		t.Fatal(err)
	}
	existing := splitter.PartPath(source, 2)
	if err := os.WriteFile(existing, []byte("existing"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := splitter.Split(source, 1024, nil); err == nil {
		t.Fatal("Split() accepted an existing destination artifact")
	}
	if _, err := os.Stat(splitter.PartPath(source, 1)); !os.IsNotExist(err) {
		t.Fatalf("Split() wrote part 001 before detecting collision: %v", err)
	}
}
