package tag

import (
	"os"
	"syscall"
)

// Flags that stop a file being replaced, renamed or deleted (sys/stat.h).
const (
	userImmutable   = 0x00000002 // Finder's "Locked", chflags uchg
	userAppend      = 0x00000004
	systemImmutable = 0x00020000
	systemAppend    = 0x00040000
)

// Locked reports whether a file is locked in macOS: with "Locked" in Finder's
// Info window, or chflags uchg. A file that doesn't exist isn't locked.
func Locked(path string) bool {
	fi, err := os.Lstat(path)
	if err != nil {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Flags&(userImmutable|userAppend|systemImmutable|systemAppend) != 0
}
