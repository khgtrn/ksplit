package checksum

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

const BufferSize = 1024 * 1024

// File returns the lowercase hexadecimal SHA-256 digest of path.
func File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("checksum: open %q: %w", path, err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.CopyBuffer(h, f, make([]byte, BufferSize)); err != nil {
		return "", fmt.Errorf("checksum: read %q: %w", path, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Read reads and validates a checksum companion file.
func Read(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("checksum: read %q: %w", path, err)
	}
	digest := strings.ToLower(strings.TrimSpace(string(data)))
	decoded, err := hex.DecodeString(digest)
	if err != nil || len(decoded) != sha256.Size {
		return "", fmt.Errorf("checksum: invalid SHA-256 in %q", path)
	}
	return digest, nil
}
