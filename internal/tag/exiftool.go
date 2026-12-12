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
	return append(args, t.Path, "-execute")
}

// escape writes a value for an argument file read with -ec.
func escape(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, "\r\n", `\n`)
	return strings.ReplaceAll(v, "\n", `\n`)
}

// Apply writes all targets with one ExifTool run. It returns ExifTool's
// output, which reports what it updated.
func Apply(ctx context.Context, exiftool, configPath string, targets []Target, backup bool) (string, error) {
	if len(targets) == 0 {
		return "", nil
	}
	for _, t := range targets {
		if err := Safe(t); err != nil {
			return "", err
		}
	}
	var argfile bytes.Buffer
	for _, t := range targets {
		for _, a := range t.Args(backup) {
			if strings.ContainsAny(a, "\n\r") {
				return "", fmt.Errorf("argument with a line break for %s", t.Path)
			}
			argfile.WriteString(a + "\n")
		}
	}
	cmd := exec.CommandContext(ctx, exiftool, "-config", configPath, "-@", "-")
	cmd.Stdin = &argfile
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	err := cmd.Run()
	msg := strings.TrimSpace(out.String() + "\n" + stderr.String())
	if err != nil {
		return msg, fmt.Errorf("exiftool: %w", err)
	}
	return msg, nil
}

// Safe refuses what fujitag must never do: write to a RAF file, or write a
// recipe into a sidecar that applies to a RAF (DSCF1234.xmp) when there is no
// RAF next to it. Such a sidecar is only created for a RAF; otherwise it may
// only have fujitag's parts removed.
func Safe(t Target) error {
	ext := filepath.Ext(t.Path)
	if strings.EqualFold(ext, ".raf") {
		return errors.New("refusing to write to a RAF file: " + t.Path)
	}
	if !strings.EqualFold(ext, ".xmp") || IsPhotoExt(filepath.Ext(strings.TrimSuffix(t.Path, ext))) {
		return nil
	}
	if RAFFor(strings.TrimSuffix(t.Path, ext)) != "" {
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
				return fmt.Errorf("refusing to write a recipe to %s: there is no RAF it belongs to", t.Path)
			}
		}
	}
	return nil
}

// RAFFor returns the RAF file next to base (a path without extension), or "".
func RAFFor(base string) string {
	for _, ext := range []string{".RAF", ".raf"} {
		if fi, err := os.Stat(base + ext); err == nil && fi.Mode().IsRegular() {
			return base + ext
		}
	}
	return ""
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
