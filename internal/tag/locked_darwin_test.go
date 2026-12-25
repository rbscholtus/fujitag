package tag

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestLocked(t *testing.T) {
	p := filepath.Join(t.TempDir(), "DSCF0001.JPG")
	if Locked(p) {
		t.Error("a missing file is locked")
	}
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if Locked(p) {
		t.Error("a new file is locked")
	}
	if err := syscall.Chflags(p, userImmutable); err != nil {
		t.Skip("can't lock files here:", err)
	}
	t.Cleanup(func() { _ = syscall.Chflags(p, 0) })
	if !Locked(p) {
		t.Error("a locked file isn't recognised")
	}
}
