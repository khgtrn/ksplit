package splitter

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"

	"ksplit/pkg/preflight"
)

const BufferSize = 1024 * 1024

type ProgressFunc func(completed, total int64)

func PartPath(source string, index int) string {
	return fmt.Sprintf("%s.ksplit_%03d", source, index)
}

func ChecksumPath(part string) string { return part + "_sha" }

// Split copies source into sequential raw-binary chunks and calculates each
// chunk's SHA-256 digest during the same read pass.
func Split(source string, chunkSize int64, progress ProgressFunc) (resultErr error) {
	if chunkSize <= 0 {
		return fmt.Errorf("splitter: chunk size must be greater than zero")
	}

	cleanSource, info, err := preflight.ExistingRegularFile(source, preflight.SubjectSource)
	if err != nil {
		return fmt.Errorf("splitter: %w", err)
	}
	if info.Size() == 0 {
		return fmt.Errorf("splitter: source file is empty")
	}
	if err := preflight.ValidFilename(filepath.Base(PartPath(cleanSource, 1))); err != nil {
		return fmt.Errorf("splitter: generated part filename is invalid: %w", err)
	}
	destination := filepath.Dir(cleanSource)
	if err := preflight.RequireWritableDirectory(destination); err != nil {
		return fmt.Errorf("splitter: %w", err)
	}
	if err := preflight.RequireNoSplitArtifacts(cleanSource); err != nil {
		return fmt.Errorf("splitter: %w", err)
	}
	partCount := (info.Size()-1)/chunkSize + 1
	if partCount > (math.MaxInt64-info.Size())/64 {
		return fmt.Errorf("splitter: output size is too large")
	}
	if err := preflight.RequireFreeSpace(destination, info.Size()+partCount*64); err != nil {
		return fmt.Errorf("splitter: %w", err)
	}

	in, err := os.Open(cleanSource)
	if err != nil {
		return fmt.Errorf("splitter: open source %q: %w", cleanSource, err)
	}
	defer func() {
		if err := in.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("splitter: close source %q: %w", cleanSource, err))
		}
	}()
	var created []string
	complete := false
	defer func() {
		if complete {
			return
		}
		for _, path := range created {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				resultErr = errors.Join(resultErr, fmt.Errorf("splitter: clean up %q: %w", path, err))
			}
		}
	}()

	buffer := make([]byte, BufferSize)
	var completed int64
	for index := 1; completed < info.Size(); index++ {
		partPath := PartPath(cleanSource, index)
		part, err := os.OpenFile(partPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return fmt.Errorf("splitter: create part %q: %w", partPath, err)
		}
		created = append(created, partPath)

		h := sha256.New()
		written, copyErr := io.CopyBuffer(io.MultiWriter(part, h), io.LimitReader(in, chunkSize), buffer)
		closeErr := part.Close()
		if copyErr != nil {
			return fmt.Errorf("splitter: write part %q: %w", partPath, copyErr)
		}
		if closeErr != nil {
			return fmt.Errorf("splitter: close part %q: %w", partPath, closeErr)
		}
		if written == 0 {
			return fmt.Errorf("splitter: no data written to part %q", partPath)
		}

		digest := hex.EncodeToString(h.Sum(nil))
		if err := os.WriteFile(ChecksumPath(partPath), []byte(digest), 0o644); err != nil {
			return fmt.Errorf("splitter: write checksum for %q: %w", partPath, err)
		}
		created = append(created, ChecksumPath(partPath))

		completed += written
		if progress != nil {
			progress(completed, info.Size())
		}
	}
	complete = true
	return nil
}
