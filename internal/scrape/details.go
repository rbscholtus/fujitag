package scrape

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rbscholtus/fujitag/internal/recipe"
)

// Longest author and description accepted, in characters.
const (
	MaxAuthor      = 80
	MaxDescription = 300
)

// Detail is what the user's AI agent adds to a recipe (fujitag describe). It
// belongs to a recipe name in one article: versions for different sensors in
// the same article share it. Details are kept apart from the recipes in
// recipes.json, because every scrape builds those again.
type Detail struct {
	URL         string   `json:"url"`
	Name        string   `json:"name"`
	Author      string   `json:"author"`
	Description string   `json:"description"`
	Tags        []string `json:"tags,omitempty"` // from recipe.Tags, most relevant first
}

func (d Detail) key() string { return detailKey(d.URL, d.Name) }

func detailKey(u, name string) string { return u + " " + recipe.NameKey(name) }

// ApplyDetails sets the author and description of each variant from
// f.Details. A recipe renamed since (extra-urls.txt) keeps its details when
// its article has one recipe and one entry.
func (f *File) ApplyDetails() {
	byKey := map[string]Detail{}
	byURL := map[string][]Detail{}
	for _, d := range f.Details {
		byKey[d.key()] = d
		byURL[d.URL] = append(byURL[d.URL], d)
	}
	names := f.namesByURL()
	for _, r := range f.Recipes {
		for _, v := range r.Variants {
			d, ok := byKey[detailKey(v.URL, r.Name)]
			if !ok && len(names[v.URL]) == 1 && len(byURL[v.URL]) == 1 {
				d = byURL[v.URL][0]
			}
			v.Author, v.Description, v.Tags = d.Author, d.Description, d.Tags
		}
	}
}

// namesByURL lists the different recipe names of each article.
func (f *File) namesByURL() map[string][]string {
	names := map[string][]string{}
	for _, r := range f.Recipes {
		for _, v := range r.Variants {
			if v.URL != "" && !slices.Contains(names[v.URL], r.Name) {
				names[v.URL] = append(names[v.URL], r.Name)
			}
		}
	}
	return names
}

// Undescribed lists the recipes without details or without tags, in order,
// with URL and Name set, and the author and description they already have.
// Call ApplyDetails first.
func (f *File) Undescribed() []Detail {
	var out []Detail
	seen := map[string]bool{}
	for _, r := range f.Recipes {
		for _, v := range r.Variants {
			d := Detail{URL: v.URL, Name: r.Name, Author: v.Author, Description: v.Description}
			if v.URL == "" || (v.Description != "" && len(v.Tags) > 0) || seen[d.key()] {
				continue
			}
			seen[d.key()] = true
			out = append(out, d)
		}
	}
	return out
}

// ReadDetails reads a JSON array of details. A field it doesn't know is an
// error, so a misspelt one isn't silently lost.
func ReadDetails(r io.Reader) ([]Detail, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var list []Detail
	if err := dec.Decode(&list); err != nil {
		return nil, fmt.Errorf("not a JSON array of url, name, author, description and tags: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("there is more text after the JSON array")
	}
	if len(list) == 0 {
		return nil, errors.New("the JSON array is empty")
	}
	return list, nil
}

// AddDetails checks list and adds it to f.Details, replacing entries for the
// same recipes. An entry may leave out the author and description of a
// recipe that has them: they're kept, and only its tags change. If anything
// is wrong it changes nothing, and the error names every problem.
func (f *File) AddDetails(list []Detail) error {
	names := f.namesByURL()
	have := map[string]Detail{}
	for _, d := range f.Details {
		have[d.key()] = d
	}
	var errs []error
	added := map[string]bool{}
	list = slices.Clone(list)
	for i := range list {
		d := &list[i]
		d.Author, d.Description = strings.TrimSpace(d.Author), strings.TrimSpace(d.Description)
		bad := func(format string, args ...any) {
			errs = append(errs, fmt.Errorf("entry %d (%s): %s", i+1, cmp.Or(d.Name, d.URL, "no name"), fmt.Sprintf(format, args...)))
		}
		at := slices.IndexFunc(names[d.URL], func(n string) bool { return recipe.NameKey(n) == recipe.NameKey(d.Name) })
		if at < 0 {
			bad("no recipe has this url and name; copy both exactly from the list")
		} else {
			d.Name = names[d.URL][at]
		}
		if added[d.key()] {
			bad("is in the file twice")
		}
		added[d.key()] = true
		if old, ok := have[d.key()]; ok && d.Author == "" && d.Description == "" {
			d.Author, d.Description = old.Author, old.Description
		}
		var msg string
		if d.Tags, msg = checkTags(d.Tags); msg != "" {
			bad("%s", msg)
		}
		if msg := checkText("author", d.Author, MaxAuthor); msg != "" {
			bad("%s", msg)
		}
		if msg := checkText("description", d.Description, MaxDescription); msg != "" {
			bad("%s", msg)
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	kept := slices.DeleteFunc(slices.Clone(f.Details), func(d Detail) bool {
		// In an article with one recipe, an entry under another name is
		// from before the recipe was renamed.
		renamed := len(names[d.URL]) == 1 && added[detailKey(d.URL, names[d.URL][0])]
		return added[d.key()] || renamed
	})
	f.Details = slices.Concat(kept, list)
	slices.SortStableFunc(f.Details, func(a, b Detail) int { return cmp.Compare(a.key(), b.key()) })
	f.ApplyDetails()
	return nil
}

// checkTags returns tags trimmed and in lower case, and what is wrong with
// them, or "".
func checkTags(tags []string) ([]string, string) {
	out := make([]string, 0, len(tags))
	var unknown []string
	for _, t := range tags {
		t = strings.ToLower(strings.TrimSpace(t))
		switch {
		case !recipe.IsTag(t):
			unknown = append(unknown, strconv.Quote(t))
		case slices.Contains(out, t):
			return out, fmt.Sprintf("tag %q is there twice", t)
		}
		out = append(out, t)
	}
	switch {
	case len(unknown) > 0:
		return out, fmt.Sprintf("%s not in the tag list (%s)", strings.Join(unknown, ", "), strings.Join(recipe.TagNames(), ", "))
	case len(out) == 0:
		return out, "tags is empty: give 2 to 4 from the tag list"
	case len(out) > recipe.MaxTags:
		return out, fmt.Sprintf("has %d tags; the most is %d", len(out), recipe.MaxTags)
	}
	return out, ""
}

// checkText says what is wrong with an author or description, or "".
func checkText(field, s string, limit int) string {
	switch n := utf8.RuneCountInString(s); {
	case s == "":
		return field + " is empty"
	case n > limit:
		return fmt.Sprintf("%s has %d characters; the most is %d", field, n, limit)
	case strings.ContainsFunc(s, unicode.IsControl):
		return field + " has a line break or control character"
	}
	return ""
}
