package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
)

// writeCSV writes a CSV file, or to stdout when path is "-".
func writeCSV(path string, stdout io.Writer, header []string, records [][]string) (err error) {
	w := stdout
	if path != "-" {
		f, err := os.Create(path)
		if err != nil {
			return fmt.Errorf("csv: %w", err)
		}
		defer func() {
			if cerr := f.Close(); err == nil {
				err = cerr
			}
		}()
		w = f
	}
	cw := csv.NewWriter(w)
	_ = cw.Write(header)
	_ = cw.WriteAll(records) // flushes; the error is in cw.Error
	if err := cw.Error(); err != nil {
		return fmt.Errorf("write csv: %w", err)
	}
	return nil
}
