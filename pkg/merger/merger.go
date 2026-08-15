package merger

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"

	"ksplit/pkg/checksum"
	"ksplit/pkg/preflight"
	"ksplit/pkg/splitter"
)

const BufferSize = 1024 * 1024

var firstPartPattern = regexp.MustCompile(`^(.*)\.ksplit_001$`)

type ProgressFunc func(completed, total int64)

func OutputPath(firstPart string) (string, error) {
	matches := firstPartPattern.FindStringSubmatch(firstPart)
	if len(matches) != 2 || matches[1] == "" {
		return "", fmt.Errorf("merger: select the first .ksplit_001 file")
	}
	return matches[1], nil
}

// Merge verifies every sequential part before appending its raw bytes.
func Merge(firstPart string, progress ProgressFunc) (resultErr error) {
	cleanFirstPart, _, err := preflight.ExistingRegularFile(firstPart, preflight.SubjectFirstPart)
	if err != nil {
		return fmt.Errorf("merger: %w", err)
	}
	output, err := OutputPath(cleanFirstPart)
	if err != nil {
		return err
	}
	if err := preflight.ValidFilename(filepath.Base(output)); err != nil {
		return fmt.Errorf("merger: invalid output filename: %w", err)
	}
	parts, total, err := discoverParts(output)
	if err != nil {
		return err
	}
	destination := filepath.Dir(output)
	if err := preflight.RequireWritableDirectory(destination); err != nil {
		return fmt.Errorf("merger: %w", err)
	}
	if err := preflight.RequireAbsent(output, preflight.SubjectOutput); err != nil {
		return fmt.Errorf("merger: %w; move or rename it first", err)
	}
	temporary := output + ".ksplit_joining"
	if err := preflight.RequireAbsent(temporary, preflight.SubjectTemporaryOutput); err != nil {
		return fmt.Errorf("merger: %w", err)
	}
	if err := preflight.RequireFreeSpace(destination, total); err != nil {
		return fmt.Errorf("merger: %w", err)
	}

	// Verify the complete set before creating a potentially very large output.
	expectedDigests := make([]string, len(parts))
	for index, partPath := range parts {
		expected, err := checksum.Read(splitter.ChecksumPath(partPath))
		if err != nil {
			return fmt.Errorf("merger: part %03d: %w", index+1, err)
		}
		actual, err := checksum.File(partPath)
		if err != nil {
			return fmt.Errorf("merger: part %03d: %w", index+1, err)
		}
		if actual != expected {
			return fmt.Errorf("merger: checksum mismatch in part %03d (%s)", index+1, partPath)
		}
		expectedDigests[index] = expected
	}

	out, err := os.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("merger: create temporary output %q: %w", temporary, err)
	}
	complete := false
	outClosed := false
	defer func() {
		if !outClosed {
			if err := out.Close(); err != nil {
				resultErr = errors.Join(resultErr, fmt.Errorf("merger: close temporary output: %w", err))
			}
		}
		if !complete {
			if err := os.Remove(temporary); err != nil && !os.IsNotExist(err) {
				resultErr = errors.Join(resultErr, fmt.Errorf("merger: clean up temporary output %q: %w", temporary, err))
			}
		}
	}()

	buffer := make([]byte, BufferSize)
	var completed int64
	for index, partPath := range parts {
		part, err := os.Open(partPath)
		if err != nil {
			return fmt.Errorf("merger: open part %03d: %w", index+1, err)
		}
		h := sha256.New()
		written, copyErr := io.CopyBuffer(io.MultiWriter(out, h), part, buffer)
		closeErr := part.Close()
		if copyErr != nil {
			return fmt.Errorf("merger: append part %03d: %w", index+1, copyErr)
		}
		if closeErr != nil {
			return fmt.Errorf("merger: close part %03d: %w", index+1, closeErr)
		}
		actual := hex.EncodeToString(h.Sum(nil))
		if actual != expectedDigests[index] {
			return fmt.Errorf("merger: part %03d changed while merging (%s)", index+1, partPath)
		}
		completed += written
		if progress != nil {
			progress(completed, total)
		}
	}

	if err := out.Close(); err != nil {
		return fmt.Errorf("merger: close output: %w", err)
	}
	outClosed = true
	if err := os.Rename(temporary, output); err != nil {
		return fmt.Errorf("merger: finalize output %q: %w", output, err)
	}
	complete = true
	return nil
}

func discoverParts(output string) ([]string, int64, error) {
	directory, base := filepath.Dir(output), filepath.Base(output)
	pattern := regexp.MustCompile(`^` + regexp.QuoteMeta(base) + `\.ksplit_([0-9]+)$`)
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, 0, fmt.Errorf("merger: scan part directory %q: %w", directory, err)
	}
	partByIndex := make(map[int]string)
	var indexes []int
	for _, entry := range entries {
		matches := pattern.FindStringSubmatch(entry.Name())
		if len(matches) != 2 {
			continue
		}
		index64, err := strconv.ParseInt(matches[1], 10, 0)
		if err != nil || index64 < 1 || index64 > int64(math.MaxInt) {
			return nil, 0, fmt.Errorf("merger: invalid part index in %q", entry.Name())
		}
		index := int(index64)
		expectedName := filepath.Base(splitter.PartPath(output, index))
		if entry.Name() != expectedName {
			return nil, 0, fmt.Errorf("merger: non-canonical part filename %q; expected %q", entry.Name(), expectedName)
		}
		partByIndex[index] = filepath.Join(directory, entry.Name())
		indexes = append(indexes, index)
	}
	if len(indexes) == 0 {
		return nil, 0, fmt.Errorf("merger: no parts found")
	}
	sort.Ints(indexes)
	var parts []string
	var total int64
	for position, index := range indexes {
		expectedIndex := position + 1
		if index != expectedIndex {
			return nil, 0, fmt.Errorf("merger: missing part %03d before part %03d", expectedIndex, index)
		}
		path := partByIndex[index]
		info, err := os.Stat(path)
		if err != nil {
			return nil, 0, fmt.Errorf("merger: inspect part %03d: %w", index, err)
		}
		if !info.Mode().IsRegular() {
			return nil, 0, fmt.Errorf("merger: part %03d is not a regular file", index)
		}
		checksumPath := splitter.ChecksumPath(path)
		checksumInfo, err := os.Stat(checksumPath)
		if err != nil {
			return nil, 0, fmt.Errorf("merger: inspect checksum for part %03d: %w", index, err)
		}
		if !checksumInfo.Mode().IsRegular() {
			return nil, 0, fmt.Errorf("merger: checksum for part %03d is not a regular file", index)
		}
		if info.Size() > math.MaxInt64-total {
			return nil, 0, fmt.Errorf("merger: total output size is too large")
		}
		parts = append(parts, path)
		total += info.Size()
	}
	return parts, total, nil
}
