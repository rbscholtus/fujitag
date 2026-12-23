package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteCSV(t *testing.T) {
	header := []string{"name", "value"}
	records := [][]string{{"plain", "-1.5"}, {"a, b", `say "hi"`}, {"two\nlines", ""}}
	want := "name,value\nplain,-1.5\n\"a, b\",\"say \"\"hi\"\"\"\n\"two\nlines\",\n"

	var out bytes.Buffer
	if err := writeCSV("-", &out, header, records); err != nil {
		t.Fatal(err)
	}
	if out.String() != want {
		t.Errorf("stdout:\n%q\nwant\n%q", out.String(), want)
	}

	path := filepath.Join(t.TempDir(), "out.csv")
	out.Reset()
	if err := writeCSV(path, &out, header, records); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Errorf("wrote to stdout with a file path: %q", out.String())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("file:\n%q\nwant\n%q", got, want)
	}

	err = writeCSV(filepath.Join(t.TempDir(), "missing", "out.csv"), &out, header, records)
	if err == nil || !strings.HasPrefix(err.Error(), "csv: ") {
		t.Errorf("err = %v, want a csv: error for a folder that doesn't exist", err)
	}
}
