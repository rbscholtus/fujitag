package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"slices"
	"testing"
)

func TestRunRecipes(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run(context.Background(), []string{"recipes", "-recipes", "testdata/recipes.json"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(&out).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 { // header and the one variant in the testdata
		t.Fatalf("got %d records, want 2:\n%v", len(records), records)
	}
	header, row := records[0], records[1]
	for col, want := range map[string]string{"Recipe": "Kodak Gold 200", "Film Simulation": "Classic Chrome", "Highlight": "-1.5", "WB Blue": "-5"} {
		i := slices.Index(header, col)
		if i < 0 {
			t.Errorf("no column %q in %v", col, header)
			continue
		}
		if row[i] != want {
			t.Errorf("%s = %q, want %q", col, row[i], want)
		}
	}
}
