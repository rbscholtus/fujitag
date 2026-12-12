package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRunVersionAndUsage(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run(context.Background(), []string{"version"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "fujitag ") {
		t.Errorf("version output = %q", out.String())
	}
	if err := run(context.Background(), []string{"nope"}, &out, &errOut); err == nil {
		t.Error("want an error for an unknown command")
	}
	if !strings.Contains(errOut.String(), "Usage:") {
		t.Error("unknown command should print the usage")
	}
}

func TestRunParse(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run(context.Background(), []string{"parse", "../../internal/scrape/testdata/kodak-gold-200.html"}, &out, &errOut)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"name": "Kodak Gold 200"`, `"film_simulation": [`, `"Classic Chrome"`, `"wb_shift_blue": [`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("parse output lacks %s:\n%s", want, out.String())
		}
	}
}

// The usage text must mention every command that run() accepts.
func TestUsageListsCommands(t *testing.T) {
	for _, cmd := range []string{"scrape", "parse", "version"} {
		if !strings.Contains(usage, "fujitag "+cmd) {
			t.Errorf("usage doesn't mention %q", cmd)
		}
	}
}

func TestRunMatchDryRun(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run(context.Background(), []string{"match", "-dry-run",
		"-recipes", "testdata/recipes.json", "-from-json", "testdata/photos.json"}, &out, &errOut)
	if err != nil {
		t.Fatal(err)
	}
	csv := out.String()
	for _, want := range []string{
		"DSCF0001.JPG,X-T5,Classic Chrome,exact,Kodak Gold 200,X-Trans V,0,Recipe: Kodak Gold 200 (Classic Chrome)",
		"DSCF0002.JPG,X-T5,Velvia,none,,,,Film Simulation: Velvia",
	} {
		if !strings.Contains(csv, want) {
			t.Errorf("CSV lacks %q:\n%s", want, csv)
		}
	}
	if strings.Contains(csv, ".RAF") {
		t.Error("RAF files must not be listed")
	}
	if err := run(context.Background(), []string{"match", "-recipes", "testdata/recipes.json", "-from-json", "testdata/photos.json"}, &out, &errOut); err == nil {
		t.Error("want an error without -dry-run")
	}
}
