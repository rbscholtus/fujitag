//go:build !darwin

package tag

// Locked reports whether a file is locked in macOS; elsewhere it never is.
func Locked(string) bool { return false }
