package scrape

import (
	"bytes"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Link is a recipe article linked from a listing page.
type Link struct {
	URL   string
	Title string // link text; may be empty for image-only links
}

// articleRE matches Fuji X Weekly post URLs: /YYYY/MM/DD/slug/.
var articleRE = regexp.MustCompile(`^https?://(?:www\.)?fujixweekly\.com/\d{4}/\d{2}/\d{2}/[^/?#]+/?$`)

// blockTags end a line of text when extracting an article.
var blockTags = map[atom.Atom]bool{
	atom.P: true, atom.Div: true, atom.Br: true, atom.Li: true, atom.Tr: true,
	atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
	atom.Figcaption: true, atom.Blockquote: true, atom.Section: true, atom.Article: true,
	atom.Hr: true, atom.Ul: true, atom.Ol: true, atom.Table: true, atom.Figure: true,
}

// skipTags are never part of the article text.
var skipTags = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Svg: true,
	atom.Nav: true, atom.Form: true, atom.Iframe: true,
}

// Article is the readable part of a recipe page.
type Article struct {
	Title string
	Lines []string
}

// ParseArticle extracts the title and the text lines of a WordPress article.
// It reads the post body (".entry-content") if there is one, else <article>,
// else <body>.
func ParseArticle(body []byte) (*Article, error) {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}
	root := findClass(doc, "entry-content")
	if root == nil {
		root = findTag(doc, atom.Article)
	}
	if root == nil {
		root = findTag(doc, atom.Body)
	}
	if root == nil {
		root = doc
	}
	var b strings.Builder
	writeText(&b, root)
	var lines []string
	for l := range strings.SplitSeq(b.String(), "\n") {
		lines = append(lines, strings.TrimSpace(l))
	}
	return &Article{Title: pageTitle(doc), Lines: lines}, nil
}

func writeText(b *strings.Builder, n *html.Node) {
	if n.Type == html.TextNode {
		b.WriteString(n.Data)
		return
	}
	if n.Type == html.ElementNode {
		if skipTags[n.DataAtom] || hasClass(n, "sharedaddy") || hasClass(n, "jp-relatedposts") {
			return
		}
		if blockTags[n.DataAtom] {
			b.WriteByte('\n')
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		writeText(b, c)
	}
	if n.Type == html.ElementNode && blockTags[n.DataAtom] {
		b.WriteByte('\n')
	}
}

// pageTitle prefers the post heading, then og:title, then <title>.
func pageTitle(doc *html.Node) string {
	if h := findClass(doc, "entry-title"); h != nil {
		return collapse(textOf(h))
	}
	var og, title string
	walk(doc, func(n *html.Node) {
		if n.DataAtom == atom.Meta && attr(n, "property") == "og:title" && og == "" {
			og = attr(n, "content")
		}
		if n.DataAtom == atom.Title && title == "" {
			title = textOf(n)
		}
	})
	if og != "" {
		return collapse(og)
	}
	title, _, _ = strings.Cut(title, " | ")
	return collapse(title)
}

// ListingLinks returns the article links in a listing page, in page order,
// without duplicates. base resolves relative links.
func ListingLinks(body []byte, base string) ([]Link, error) {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return nil, fmt.Errorf("parse base url: %w", err)
	}
	root := findClass(doc, "entry-content")
	if root == nil {
		root = doc
	}
	var links []Link
	index := map[string]int{}
	walk(root, func(n *html.Node) {
		if n.DataAtom != atom.A {
			return
		}
		ref, err := baseURL.Parse(attr(n, "href"))
		if err != nil {
			return
		}
		ref.Fragment, ref.RawQuery = "", ""
		u := ref.String()
		if !articleRE.MatchString(u) {
			return
		}
		if !strings.HasSuffix(u, "/") {
			u += "/"
		}
		title := collapse(textOf(n))
		if i, ok := index[u]; ok {
			if links[i].Title == "" {
				links[i].Title = title
			}
			return
		}
		index[u] = len(links)
		links = append(links, Link{URL: u, Title: title})
	})
	return links, nil
}

func walk(n *html.Node, f func(*html.Node)) {
	f(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, f)
	}
}

func findTag(n *html.Node, a atom.Atom) *html.Node {
	var found *html.Node
	walk(n, func(m *html.Node) {
		if found == nil && m.Type == html.ElementNode && m.DataAtom == a {
			found = m
		}
	})
	return found
}

func findClass(n *html.Node, class string) *html.Node {
	var found *html.Node
	walk(n, func(m *html.Node) {
		if found == nil && hasClass(m, class) {
			found = m
		}
	})
	return found
}

func hasClass(n *html.Node, class string) bool {
	if n.Type != html.ElementNode {
		return false
	}
	for c := range strings.FieldsSeq(attr(n, "class")) {
		if c == class {
			return true
		}
	}
	return false
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func textOf(n *html.Node) string {
	var b strings.Builder
	walk(n, func(m *html.Node) {
		if m.Type == html.TextNode {
			b.WriteString(m.Data)
		}
	})
	return b.String()
}

func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
