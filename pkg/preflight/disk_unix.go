//go:build !windows

package preflight

import (
	"fmt"
	"math"

	"golang.org/x/sys/unix"
)

func availableBytes(path string) (int64, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return 0, err
	}
	if stat.Bsize <= 0 {
		return 0, fmt.Errorf("filesystem returned an invalid block size")
	}
	blockSize := uint64(stat.Bsize)
	if uint64(stat.Bavail) > uint64(math.MaxInt64)/blockSize {
		return math.MaxInt64, nil
	}
	bytes := uint64(stat.Bavail) * blockSize
	return int64(bytes), nil
}
