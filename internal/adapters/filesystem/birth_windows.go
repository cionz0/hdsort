//go:build windows

package filesystem

import (
	"io/fs"
	"syscall"
	"time"
)

func birthTime(_ string, info fs.FileInfo) time.Time {
	stat, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok || stat == nil {
		return time.Time{}
	}
	if stat.CreationTime.LowDateTime == 0 && stat.CreationTime.HighDateTime == 0 {
		return time.Time{}
	}
	return time.Unix(0, stat.CreationTime.Nanoseconds())
}
