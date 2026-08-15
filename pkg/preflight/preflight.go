package preflight

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const MinimumReserve int64 = 64 * 1024 * 1024

var windowsReservedName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])(\..*)?$`)

// ExistingRegularFile validates a source path and returns its cleaned absolute
// path and metadata. Returning an absolute path also makes later output naming
// independent of changes to the process working directory.
func ExistingRegularFile(path string, subject Subject) (string, os.FileInfo, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", nil, &Error{Code: CodeEmptyPath, Subject: subject}
	}
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return "", nil, &Error{Code: CodeResolvePath, Subject: subject, Path: path, Err: err}
	}
	if err := ValidFilename(filepath.Base(abs)); err != nil {
		return "", nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", nil, &Error{Code: CodeInspectPath, Subject: subject, Path: abs, Err: err}
	}
	if !info.Mode().IsRegular() {
		return "", nil, &Error{Code: CodeNotRegular, Subject: subject, Path: abs}
	}
	return abs, info, nil
}

// ValidFilename applies the portable subset required by Windows, macOS and
// Linux so a part set can be moved between supported platforms safely.
func ValidFilename(name string) error {
	if name == "" || name == "." || name == ".." {
		return &Error{Code: CodeFilenameEmpty, Name: name}
	}
	if strings.TrimSpace(name) == "" {
		return &Error{Code: CodeFilenameWhitespace, Name: name}
	}
	if strings.HasSuffix(name, " ") || strings.HasSuffix(name, ".") {
		return &Error{Code: CodeFilenameTrailing, Name: name}
	}
	if strings.ContainsAny(name, `<>:"/\|?*`) {
		return &Error{Code: CodeFilenameCharacter, Name: name}
	}
	for _, r := range name {
		if r < 32 || r == 127 {
			return &Error{Code: CodeFilenameControl, Name: name}
		}
	}
	if windowsReservedName.MatchString(name) {
		return &Error{Code: CodeFilenameReserved, Name: name}
	}
	if len([]byte(name)) > 255 {
		return &Error{Code: CodeFilenameTooLong, Name: name}
	}
	return nil
}

func RequireAbsent(path string, subject Subject) error {
	_, err := os.Lstat(path)
	if err == nil {
		return &Error{Code: CodeAlreadyExists, Subject: subject, Path: path}
	}
	if !os.IsNotExist(err) {
		return &Error{Code: CodeInspectPath, Subject: subject, Path: path, Err: err}
	}
	return nil
}

func RequireNoSplitArtifacts(source string) error {
	directory, base := filepath.Dir(source), filepath.Base(source)
	entries, err := os.ReadDir(directory)
	if err != nil {
		return &Error{Code: CodeScanDirectory, Subject: SubjectDestination, Path: directory, Err: err}
	}
	prefix := base + ".ksplit_"
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		remainder := strings.TrimSuffix(strings.TrimPrefix(name, prefix), "_sha")
		if remainder != "" && strings.Trim(remainder, "0123456789") == "" {
			return &Error{Code: CodeArtifactConflict, Path: filepath.Join(directory, name)}
		}
	}
	return nil
}

func RequireWritableDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return &Error{Code: CodeInspectPath, Subject: SubjectDestination, Path: path, Err: err}
	}
	if !info.IsDir() {
		return &Error{Code: CodeNotDirectory, Subject: SubjectDestination, Path: path}
	}
	probe, err := os.CreateTemp(path, ".ksplit-write-test-*")
	if err != nil {
		return &Error{Code: CodeNotWritable, Subject: SubjectDestination, Path: path, Err: err}
	}
	probePath := probe.Name()
	if err := probe.Close(); err != nil {
		if removeErr := os.Remove(probePath); removeErr != nil && !os.IsNotExist(removeErr) {
			return &Error{Code: CodeWriteProbe, Subject: SubjectDestination, Path: path, Err: fmt.Errorf("close probe: %v; remove probe: %w", err, removeErr)}
		}
		return &Error{Code: CodeWriteProbe, Subject: SubjectDestination, Path: path, Err: err}
	}
	if err := os.Remove(probePath); err != nil {
		return &Error{Code: CodeWriteProbe, Subject: SubjectDestination, Path: path, Err: err}
	}
	return nil
}

// RequiredWithReserve adds 1% headroom, with a minimum of 64 MiB.
func RequiredWithReserve(payload int64) (int64, error) {
	if payload < 0 {
		return 0, &Error{Code: CodeNegativeSize}
	}
	reserve := payload / 100
	if reserve < MinimumReserve {
		reserve = MinimumReserve
	}
	if payload > math.MaxInt64-reserve {
		return 0, &Error{Code: CodeSizeTooLarge}
	}
	return payload + reserve, nil
}

func RequireFreeSpace(directory string, payload int64) error {
	required, err := RequiredWithReserve(payload)
	if err != nil {
		return err
	}
	available, err := availableBytes(directory)
	if err != nil {
		return &Error{Code: CodeFreeSpaceCheck, Subject: SubjectDestination, Path: directory, Err: err}
	}
	if available < required {
		return &Error{Code: CodeInsufficientSpace, Subject: SubjectDestination, Path: directory, Required: required, Available: available}
	}
	return nil
}

func ByteCount(bytes int64) string {
	const unit = int64(1024)
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := unit, 0
	for value := bytes / unit; value >= unit && exp < 5; value /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
