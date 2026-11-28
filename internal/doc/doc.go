// Package doc renders a `///` block for each backend.
//
// The schema carries C#'s XML doc format, because C# is the one consumer whose
// tools read nothing else: IntelliSense shows a doc comment only from its
// <summary>. So C# gets the block as written, and a block with no tags at all
// is wrapped in <summary> for it. Go and Rust get plain text: the tags read as
// what they say, the entities decoded, and nothing a reader has to parse.
package doc

import (
	"html"
	"regexp"
	"strings"
)

// CSharp is the block as C# doc-comment lines, without the `///`. A block
// that holds XML is passed through; one that holds none is plain text, so it
// is escaped and wrapped in <summary>.
func CSharp(doc string) []string {
	if doc == "" {
		return nil
	}
	if isXML(doc) {
		return strings.Split(doc, "\n")
	}
	lines := strings.Split(xmlEscape(doc), "\n")
	if len(lines) == 1 {
		return []string{"<summary>" + lines[0] + "</summary>"}
	}
	return append(append([]string{"<summary>"}, lines...), "</summary>")
}

// Plain is the block as plain text lines: tags read out, entities decoded,
// paragraphs kept apart by one empty line.
func Plain(doc string) []string {
	if doc == "" {
		return nil
	}
	text := doc
	if isXML(doc) {
		text = html.UnescapeString(tag.ReplaceAllStringFunc(doc, readTag))
	}
	var out []string
	blank := true
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if l == "" {
			if !blank {
				out = append(out, "")
			}
			blank = true
			continue
		}
		out = append(out, l)
		blank = false
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

var (
	tag  = regexp.MustCompile(`<(/?)([A-Za-z]+)((?:\s+[A-Za-z]+\s*=\s*"[^"]*")*)\s*(/?)>`)
	attr = regexp.MustCompile(`([A-Za-z]+)\s*=\s*"([^"]*)"`)
)

// isXML reports whether the block uses C#'s doc tags. A `<` that opens no
// tag -- `a < b` -- leaves it plain text.
func isXML(doc string) bool { return tag.MatchString(doc) }

// blocks are the tags whose content is a paragraph of its own.
var blocks = map[string]bool{
	"summary": true, "remarks": true, "returns": true, "value": true,
	"example": true, "para": true, "code": true, "list": true, "item": true,
}

// readTag is one tag as plain text. A reference reads as the name it refers
// to, a block tag as a paragraph break, everything else as nothing.
func readTag(t string) string {
	m := tag.FindStringSubmatch(t)
	closing, name, attrs, self := m[1] == "/", strings.ToLower(m[2]), m[3], m[4] == "/"
	if name == "br" {
		return "\n"
	}
	if !closing {
		for _, a := range attr.FindAllStringSubmatch(attrs, -1) {
			switch strings.ToLower(a[1]) {
			case "cref", "name", "langword":
				if self {
					return refName(a[2])
				}
			case "href":
				if self {
					return a[2]
				}
			}
		}
	}
	if blocks[name] {
		return "\n\n"
	}
	return ""
}

// refName is a cref without its kind prefix or namespace: `T:Shop.Show` and
// `Shop.Show` both read as `Show`, because a reader of another language has
// neither C#'s namespaces nor its prefixes.
func refName(cref string) string {
	if len(cref) > 2 && cref[1] == ':' {
		cref = cref[2:]
	}
	if i := strings.LastIndexByte(cref, '.'); i >= 0 && i < len(cref)-1 {
		cref = cref[i+1:]
	}
	return cref
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}
