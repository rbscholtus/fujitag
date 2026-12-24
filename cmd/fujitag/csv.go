package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
)

// writeCSV writes a CSV file, or to stdout when path is "-".
func writeCSV(path string, stdout io.Writer, header []string, records [][]string) error {
	return writeOut("csv", path, stdout, func(w io.Writer) error {
		cw := csv.NewWriter(w)
		_ = cw.Write(header)
		_ = cw.WriteAll(records) // flushes; the error is in cw.Error
		if err := cw.Error(); err != nil {
			return fmt.Errorf("write csv: %w", err)
		}
		return nil
	})
}

// writeOut calls write with the file at path, created, or with stdout when
// path is "-". what starts the error message when the file can't be created.
func writeOut(what, path string, stdout io.Writer, write func(io.Writer) error) (err error) {
	if path == "-" {
		return write(stdout)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	return write(f)
}
