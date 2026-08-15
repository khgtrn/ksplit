package preflight

import (
	"math"
	"testing"
)

func TestValidFilename(t *testing.T) {
	for _, name := range []string{"archive.bin", "dữ liệu 2026.bin", "file.name"} {
		if err := ValidFilename(name); err != nil {
			t.Errorf("ValidFilename(%q) error = %v", name, err)
		}
	}
	for _, name := range []string{"", " ", "CON", "lpt1.txt", "bad?.bin", "trailing."} {
		if err := ValidFilename(name); err == nil {
			t.Errorf("ValidFilename(%q) accepted an invalid portable name", name)
		}
	}
}

func TestRequiredWithReserve(t *testing.T) {
	got, err := RequiredWithReserve(1024)
	if err != nil {
		t.Fatal(err)
	}
	if want := int64(1024) + MinimumReserve; got != want {
		t.Fatalf("RequiredWithReserve() = %d, want %d", got, want)
	}
	if _, err := RequiredWithReserve(math.MaxInt64); err == nil {
		t.Fatal("RequiredWithReserve() accepted an overflowing size")
	}
}
