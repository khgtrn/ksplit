package merger_test

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ksplit/pkg/merger"
	"ksplit/pkg/splitter"
)

func TestSplitMergeRoundTrip(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "archive.bin")
	original := bytes.Repeat([]byte("KSplit\x00binary\xff"), 300000)
	if err := os.WriteFile(source, original, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := splitter.Split(source, 1024*1024, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	if err := merger.Merge(splitter.PartPath(source, 1), nil); err != nil {
		t.Fatalf("Merge() error = %v", err)
	}
	restored, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(restored) != sha256.Sum256(original) {
		t.Fatal("restored file differs from original")
	}
}

func TestMergeDetectsCorruption(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "corrupt.bin")
	if err := os.WriteFile(source, bytes.Repeat([]byte{0x5a}, 2500), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := splitter.Split(source, 1000, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	partTwo := splitter.PartPath(source, 2)
	f, err := os.OpenFile(partTwo, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt([]byte{0xff}, 0); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	err = merger.Merge(splitter.PartPath(source, 1), nil)
	if err == nil || !strings.Contains(err.Error(), "part 002") {
		t.Fatalf("Merge() error = %v, want corruption in part 002", err)
	}
	if _, statErr := os.Stat(source); !os.IsNotExist(statErr) {
		t.Fatalf("corrupt merge left an output file: %v", statErr)
	}
}

func TestMergeRejectsWrongEntryPoint(t *testing.T) {
	if err := merger.Merge("file.ksplit_002", nil); err == nil {
		t.Fatal("Merge() accepted a non-first part")
	}
}

func TestMergeRejectsMissingIntermediatePart(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "missing.bin")
	if err := os.WriteFile(source, bytes.Repeat([]byte{0x7a}, 2500), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := splitter.Split(source, 1000, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(splitter.PartPath(source, 2)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(splitter.ChecksumPath(splitter.PartPath(source, 2))); err != nil {
		t.Fatal(err)
	}
	err := merger.Merge(splitter.PartPath(source, 1), nil)
	if err == nil || !strings.Contains(err.Error(), "missing part 002") {
		t.Fatalf("Merge() error = %v, want missing part 002", err)
	}
	if _, statErr := os.Stat(source); !os.IsNotExist(statErr) {
		t.Fatalf("invalid merge left an output file: %v", statErr)
	}
}
