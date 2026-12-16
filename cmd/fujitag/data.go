package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/rbscholtus/fujitag/internal/scrape"
)

// recipesFile is the recipe list's name in the data folder.
const recipesFile = "recipes.json"

// dataDir is where fujitag keeps its files, so it works from any folder.
func dataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("data folder: %w", err)
	}
	return filepath.Join(home, ".fujitag"), nil
}

// articleList reads a list of article URLs. If the file at its default place
// doesn't exist, it is created with the defaults first; from then on it is the
// user's, and used exactly as it is. A file the user named must exist.
func articleList(path, defaults string, named bool, stderr io.Writer) ([]scrape.Extra, error) {
	if !named {
		if err := createFile(path, defaults, stderr); err != nil {
			return nil, err
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("article list: %w", err)
	}
	defer func() { _ = f.Close() }()
	list, err := scrape.ParseExtras(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return list, nil
}

// createFile writes a new file; an existing one is left alone.
func createFile(path, text string, stderr io.Writer) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("article list: %w", err)
	}
	_, err = f.WriteString(text)
	if err := errors.Join(err, f.Close()); err != nil {
		return fmt.Errorf("article list: %w", err)
	}
	fmt.Fprintln(stderr, "created", path)
	return nil
}
