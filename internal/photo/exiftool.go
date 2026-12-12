package photo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
)

// ReadExifTool runs ExifTool on the files and returns one JSON object per
// file, with the Tags this package decodes plus extra (group-qualified) tags.
// configPath, if set, is passed with -config (fujitag's XMP namespace). File
// names are passed on stdin, so any number of files works.
func ReadExifTool(ctx context.Context, exiftool, configPath string, extra, files []string) ([]map[string]any, error) {
	if len(files) == 0 {
		return nil, nil
	}
	var args []string
	if configPath != "" {
		args = append(args, "-config", configPath)
	}
	args = append(args, "-j", "-n", "-G1", "-fast", "-charset", "filename=utf8")
	for _, t := range append(slices.Clone(Tags), extra...) {
		args = append(args, "-"+t)
	}
	args = append(args, "-@", "-")
	cmd := exec.CommandContext(ctx, exiftool, args...)
	cmd.Stdin = strings.NewReader(strings.Join(files, "\n") + "\n")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	// ExifTool exits 1 when some files couldn't be read but still reports
	// the others; only fail when there's no output at all.
	if err != nil && len(bytes.TrimSpace(out)) == 0 {
		return nil, fmt.Errorf("exiftool: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return ParseJSON(bytes.NewReader(out))
}

// ParseJSON reads ExifTool's -j output, e.g. a file saved with
// "exiftool -j -n -G1 ... > photos.json".
func ParseJSON(r io.Reader) ([]map[string]any, error) {
	var objs []map[string]any
	if err := json.NewDecoder(r).Decode(&objs); err != nil {
		return nil, fmt.Errorf("read exiftool json: %w", err)
	}
	return objs, nil
}
