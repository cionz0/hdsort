//go:build !darwin && !linux && !windows

package filesystem

import (
	"io/fs"
	"time"
)

func birthTime(string, fs.FileInfo) time.Time {
	return time.Time{}
}
