//go:build darwin

package filesystem

import (
	"io/fs"
	"syscall"
	"time"
)

func birthTime(_ string, info fs.FileInfo) time.Time {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat == nil {
		return time.Time{}
	}
	spec := stat.Birthtimespec
	if spec.Sec == 0 && spec.Nsec == 0 {
		return time.Time{}
	}
	return time.Unix(spec.Sec, spec.Nsec)
}
