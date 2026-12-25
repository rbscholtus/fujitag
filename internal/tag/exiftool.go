package tag

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Target is one file to change and its changes.
type Target struct {
	Path    string
	Kind    Kind
	Changes []Change
	// Delete: the target is a sidecar with nothing left in it once
	// fujitag's parts are removed, so the file is deleted instead.
	Delete bool
	// Rename is a new name for a sidecar, in the same folder, given while
	// it's written: the shared DSCF1234.xmp of earlier versions moves to
	// DSCF1234.RAF.xmp. ExifTool never renames over an existing file.
	Rename string
	// Locked: macOS doesn't let the file be changed, so it's skipped.
	Locked bool
}

// Action is what Apply did to a file.
type Action string

// Actions.
const (
	Updated Action = "updated"
	Created Action = "created"
	Renamed Action = "renamed"
	Deleted Action = "deleted"
	Failed  Action = "failed" // the file is as it was; Result.Err says why
)

// Result is what happened to one target.
type Result struct {
	Target Target
	Action Action
	Err    error
}

// WriteConfig saves the ExifTool config in dir and returns its path.
func WriteConfig(dir string) (string, error) {
	path := filepath.Join(dir, "fujitag.config")
	if err := os.WriteFile(path, Config, 0o600); err != nil {
		return "", fmt.Errorf("write exiftool config: %w", err)
	}
	return path, nil
}

// Args are the ExifTool arguments for one target, one per line of an
// argument file. Values are C-escaped (-ec), so descriptions keep their
// line breaks.
func (t Target) Args(backup bool) []string {
	args := []string{"-ec", "-P", "-charset", "filename=utf8"}
	if !backup {
		args = append(args, "-overwrite_original")
	}
	if t.Kind == JPEG {
		args = append(args, "-IPTC:CodedCharacterSet=UTF8")
	}
	for _, c := range t.Changes {
		if len(c.Values) == 0 {
			args = append(args, "-"+c.Tag+"=")
			continue
		}
		if c.List {
			args = append(args, "-"+c.Tag+"=")
		}
		for _, v := range c.Values {
			args = append(args, "-"+c.Tag+"="+escape(v))
		}
	}
	if t.Rename != "" {
		args = append(args, "-FileName="+t.Rename)
	}
	return append(args, t.Path, "-execute")
}

// escape writes a value for an argument file read with -ec.
func escape(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, "\r\n", `\n`)
	return strings.ReplaceAll(v, "\n", `\n`)
}

// Apply writes all targets with one ExifTool run, and returns what happened to
// each, in the same order. A file that can't be written doesn't stop the
// others. The error is for when nothing could be written, or the run was
// interrupted.
func Apply(ctx context.Context, exiftool, configPath string, targets []Target, backup bool) ([]Result, error) {
	results := make([]Result, len(targets))
	var argfile bytes.Buffer
	for i, t := range targets {
		if err := Safe(t); err != nil {
			return nil, err
		}
		results[i] = Result{Target: t, Action: Updated}
		if t.Delete {
			results[i].Action = Deleted
			continue
		}
		if t.Rename != "" {
			results[i].Action = Renamed
		} else if _, err := os.Lstat(t.Path); errors.Is(err, os.ErrNotExist) {
			results[i].Action = Created
		}
		// After each file, ExifTool prints a marker with its number: with the
		// status to standard output, and after any messages to standard error.
		args := append([]string{"-echo3", marker(i) + "${status}", "-echo4", marker(i)}, t.Args(backup)...)
		for _, a := range args {
			if strings.ContainsAny(a, "\n\r") {
				return nil, fmt.Errorf("argument with a line break for %s", t.Path)
			}
			argfile.WriteString(a + "\n")
		}
	}
	if argfile.Len() > 0 {
		cmd := exec.CommandContext(ctx, exiftool, "-config", configPath, "-@", "-")
		cmd.Stdin = &argfile
		var out, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &stderr
		err := cmd.Run()
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			return nil, fmt.Errorf("exiftool: %w", err)
		}
		readResults(results, out.String(), stderr.String(), err)
		if ctx.Err() != nil {
			return results, fmt.Errorf("exiftool: %w", ctx.Err())
		}
	}
	for i, r := range results {
		if r.Action != Deleted {
			continue
		}
		if err := os.Remove(r.Target.Path); err != nil {
			results[i].Action, results[i].Err = Failed, err
		}
	}
	return results, nil
}

// marker is the text ExifTool prints after target i.
func marker(i int) string { return fmt.Sprintf("{fujitag %d}", i) }

// readResults marks the targets ExifTool couldn't write as failed, with its
// messages. A target without a marker wasn't reached: runErr says why.
func readResults(results []Result, out, stderr string, runErr error) {
	status := map[string]string{}
	for line := range strings.Lines(out) {
		if m, st, ok := strings.Cut(strings.TrimSpace(line), "}"); ok {
			status[m+"}"] = st
		}
	}
	for i := range results {
		r := &results[i]
		if r.Target.Delete {
			continue
		}
		msg, rest, found := strings.Cut(stderr, marker(i))
		if found {
			stderr = rest
		}
		msg = strings.Join(strings.Fields(msg), " ")
		st, done := status[marker(i)]
		switch {
		case done && st == "0":
			continue
		case msg != "":
			r.Err = errors.New(msg)
		case runErr != nil:
			r.Err = fmt.Errorf("exiftool: %w", runErr)
		default:
			r.Err = errors.New("exiftool didn't report a result")
		}
		r.Action = Failed
	}
}

// housekeeping are XMP tags that say nothing about the photo: a sidecar
// holding only these (and fujitag's own data) is empty.
var housekeeping = []string{"XMP-x:XMPToolkit", "XMP-xmp:MetadataDate",
	"XMP-photoshop:SidecarForExtension", // FastRawViewer's note of the file it belongs to
}

// LeavesEmpty reports whether a sidecar, read as obj (with XMP:all), has no
// XMP data left once the changes, which only remove fujitag's parts, are
// made: then it can be deleted instead.
func LeavesEmpty(obj map[string]any, changes []Change) bool {
	removed := map[string]bool{}
	for _, c := range changes {
		if len(c.Values) == 0 {
			removed[c.Tag] = true
		}
	}
	for k := range obj {
		if !strings.HasPrefix(k, "XMP-") || strings.HasPrefix(k, "XMP-fujitag:") ||
			slices.Contains(housekeeping, k) || removed[k] {
			continue
		}
		return false
	}
	return true
}

// Safe refuses what fujitag must never do: write to (or delete) a RAF or a
// photo, rename anything but a sidecar (or out of its folder), or write a
// recipe into a sidecar whose file doesn't exist: DSCF1234.RAF.xmp needs
// DSCF1234.RAF, and DSCF1234.xmp (earlier versions) a RAF, JPEG or HEIF.
// Only sidecars are ever deleted or renamed.
func Safe(t Target) error {
	ext := filepath.Ext(t.Path)
	if strings.EqualFold(ext, ".raf") {
		return errors.New("refusing to write to a RAF file: " + t.Path)
	}
	if t.Delete && !isXMP(t.Path) {
		return errors.New("refusing to delete a file that isn't a sidecar: " + t.Path)
	}
	path := t.Path
	if t.Rename != "" {
		if t.Delete || !isXMP(t.Path) || !isXMP(t.Rename) || filepath.Base(t.Rename) != t.Rename {
			return fmt.Errorf("refusing to rename %s to %s: only a sidecar is renamed, within its folder", t.Path, t.Rename)
		}
		path = filepath.Join(filepath.Dir(t.Path), t.Rename)
	}
	if t.Delete || !isXMP(path) || sidecarHasFile(path) {
		return nil
	}
	for _, c := range t.Changes {
		for _, v := range c.Values {
			if c.Tag == "XMP-xmp:MetadataDate" {
				continue
			}
			bad := strings.HasPrefix(c.Tag, "XMP-fujitag:") || IsOwnKeyword(v) || isOwnHierarchical(v) ||
				slices.ContainsFunc(strings.Split(v, "\n"), IsOwnLine) ||
				(strings.HasSuffix(c.Tag, ":Title") && v != "")
			if bad {
				return fmt.Errorf("refusing to write a recipe to %s: there is no photo it belongs to", path)
			}
		}
	}
	return nil
}

func isXMP(path string) bool { return strings.EqualFold(filepath.Ext(path), ".xmp") }

// sidecarHasFile reports whether the file a sidecar belongs to exists:
// DSCF1234.RAF for DSCF1234.RAF.xmp, a RAF, JPEG or HEIF for DSCF1234.xmp.
func sidecarHasFile(path string) bool {
	owner := strings.TrimSuffix(path, filepath.Ext(path))
	if e := filepath.Ext(owner); strings.EqualFold(e, ".raf") || IsPhotoExt(e) {
		fi, err := os.Stat(owner)
		return err == nil && fi.Mode().IsRegular()
	}
	return HasShot(owner)
}

// HasShot reports whether a RAF, JPEG or HEIF exists for base (a path
// without extension).
func HasShot(base string) bool {
	for _, ext := range []string{".RAF", ".raf", ".JPG", ".jpg", ".JPEG", ".jpeg", ".HIF", ".hif", ".HEIF", ".heif", ".HEIC", ".heic"} {
		if fi, err := os.Stat(base + ext); err == nil && fi.Mode().IsRegular() {
			return true
		}
	}
	return false
}

// IsPhotoExt reports whether an extension is a JPEG or HEIF one: the only
// files fujitag records a recipe in.
func IsPhotoExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg", ".hif", ".heif", ".heic":
		return true
	}
	return false
}
