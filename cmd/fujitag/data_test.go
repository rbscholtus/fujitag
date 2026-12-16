package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rbscholtus/fujitag/internal/scrape"
)

func TestArticleList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "skip-urls.txt")
	var log bytes.Buffer

	// Missing: created with the defaults, and the user is told.
	got, err := articleList(path, scrape.DefaultSkip, false, &log)
	if err != nil || len(got) == 0 {
		t.Fatalf("defaults: %v, %v", got, err)
	}
	if !strings.Contains(log.String(), "created "+path) {
		t.Errorf("log %q", log.String())
	}

	// Edited or emptied: used as it is, and left alone.
	for text, want := range map[string]int{"https://example.com/a/\n": 1, "": 0} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := articleList(path, scrape.DefaultSkip, false, io.Discard)
		if err != nil || len(got) != want {
			t.Errorf("%q: %v, %v", text, got, err)
		}
		if data, _ := os.ReadFile(path); string(data) != text {
			t.Errorf("file changed from %q to %q", text, data)
		}
	}

	// A file named with a flag must exist; it isn't created.
	named := filepath.Join(t.TempDir(), "mine.txt")
	if _, err := articleList(named, scrape.DefaultSkip, true, io.Discard); err == nil {
		t.Error("want an error for a missing named file")
	}
	if _, err := os.Stat(named); err == nil {
		t.Error("named file created")
	}
}

func TestDefaultExtrasParse(t *testing.T) {
	list, err := scrape.ParseExtras(strings.NewReader(scrape.DefaultExtras))
	if err != nil || len(list) == 0 || list[0].Name != "Kodak Portra 160" {
		t.Errorf("%v, %v", list, err)
	}
}

// scrape keeps its files in ~/.fujitag whatever the current folder is. With
// -offline and no saved pages it stops after creating the lists.
func TestScrapeDataFolder(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(cwd)
	if err := run(context.Background(), []string{"scrape", "-offline"}, io.Discard, io.Discard); err == nil {
		t.Error("want an error without saved pages")
	}
	for _, f := range []string{"extra-urls.txt", "skip-urls.txt", "cache"} {
		if _, err := os.Stat(filepath.Join(home, ".fujitag", f)); err != nil {
			t.Error(err)
		}
	}
	if entries, _ := os.ReadDir(cwd); len(entries) != 0 {
		t.Errorf("files in the current folder: %v", entries)
	}
}

func TestHelp(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, args := range [][]string{{"tag", "-h"}, {"scrape", "--help"}, {"parse", "-h"}, {"help", "tag"}, {"help", "help"}} {
		var out, errOut bytes.Buffer
		if err := run(context.Background(), args, &out, &errOut); err != nil {
			t.Errorf("%v: %v", args, err)
		}
		if !strings.Contains(out.String(), "Usage:") || errOut.Len() != 0 {
			t.Errorf("%v: stdout %q, stderr %q", args, out.String(), errOut.String())
		}
	}

	// -h shows the everyday flags, -help-all every flag.
	for _, cmd := range []struct{ name, everyday, advanced string }{{"tag", "-dry-run", "-threshold"}, {"scrape", "-listing", "-cache"}} {
		var short, all bytes.Buffer
		if err := errors.Join(
			run(context.Background(), []string{cmd.name, "-h"}, &short, io.Discard),
			run(context.Background(), []string{cmd.name, "-help-all"}, &all, io.Discard)); err != nil {
			t.Fatal(err)
		}
		if s := short.String(); !strings.Contains(s, "  "+cmd.everyday) || strings.Contains(s, "  "+cmd.advanced) || !strings.Contains(s, "fujitag "+cmd.name+" -help-all") {
			t.Errorf("%s -h:\n%s", cmd.name, s)
		}
		if s := all.String(); !strings.Contains(s, "  "+cmd.everyday) || !strings.Contains(s, "  "+cmd.advanced) {
			t.Errorf("%s -help-all:\n%s", cmd.name, s)
		}
	}

	// A wrong flag gives one error, not all the flags.
	var out, errOut bytes.Buffer
	err := run(context.Background(), []string{"tag", "-nope"}, &out, &errOut)
	if err == nil || !strings.Contains(err.Error(), `run "fujitag tag -h"`) || out.Len()+errOut.Len() != 0 {
		t.Errorf("err %v, stdout %q, stderr %q", err, out.String(), errOut.String())
	}
}

func TestTagMissingPrerequisites(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	err := run(context.Background(), []string{"tag", "-exiftool", "no-such-exiftool", home}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "brew install exiftool") {
		t.Errorf("no ExifTool: %v", err)
	}
	err = run(context.Background(), []string{"tag", "-dry-run", "-from-json", "testdata/photos.json"}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), `run "fujitag scrape" first`) {
		t.Errorf("no recipes: %v", err)
	}
}
