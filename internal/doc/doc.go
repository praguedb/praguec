// Package doc renders a doc comment for each backend.
//
// The schema carries C#'s XML doc format (ECMA-334, Annex D), because C# is
// the one consumer whose tools read nothing else: IntelliSense shows a doc
// comment only from its <summary>. So C# gets the comment as written, and one
// with no tags at all is wrapped in <summary> for it. Rust gets Markdown,
// which rustdoc renders: <c> is a code span, <code> a fenced block, a cref an
// intra-doc link. Go gets plain text, since godoc renders neither.
package doc

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// CSharp is the comment as C# doc-comment lines, without the `///`. A comment
// that holds XML is passed through; one that holds none is plain text, so it is
// escaped and wrapped in <summary>.
func CSharp(doc string) []string {
	if doc == "" {
		return nil
	}
	if IsXML(doc) {
		return strings.Split(doc, "\n")
	}
	lines := strings.Split(escape(doc), "\n")
	if len(lines) == 1 {
		return []string{"<summary>" + lines[0] + "</summary>"}
	}
	return append(append([]string{"<summary>"}, lines...), "</summary>")
}

// Plain is the comment as plain text lines.
func Plain(doc string) []string { return render(doc, false) }

// Markdown is the comment as Markdown lines, for rustdoc.
func Markdown(doc string) []string { return render(doc, true) }

// IsXML reports whether the comment uses doc tags. A `<` that opens no tag --
// `a < b` -- leaves it plain text.
func IsXML(doc string) bool { return tagLike.MatchString(doc) }

// WellFormed reports whether an XML comment parses, which is what the C#
// compiler warns about when it does not. A plain-text comment always is.
func WellFormed(doc string) error {
	if !IsXML(doc) {
		return nil
	}
	dec := xml.NewDecoder(strings.NewReader("<doc>" + doc + "</doc>"))
	for {
		if _, err := dec.Token(); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
	}
}

// sections are the tags that, at the top of a comment, are a part of it.
var sections = map[string]bool{"summary": true, "remarks": true, "returns": true, "value": true, "example": true}

var tagLike = regexp.MustCompile(`<(/?)[A-Za-z][A-Za-z0-9]*(\s[^<>]*)?/?>`)

func render(doc string, md bool) []string {
	if doc == "" {
		return nil
	}
	if !IsXML(doc) {
		return tidy(doc)
	}
	r := &renderer{md: md}
	r.open("")
	if err := r.run(doc); err != nil {
		// A comment that does not parse is warned about at check time; what
		// it says is still worth carrying, so the tags are dropped and the
		// text kept.
		return tidy(tagLike.ReplaceAllString(doc, ""))
	}
	return tidy(r.assemble())
}

// open starts a top-level section, where what follows is written.
func (r *renderer) open(name string) {
	s := &section{name: name}
	r.secs = append(r.secs, s)
	r.cur = &s.b
}

// assemble puts the summary first, wherever it was written, because rustdoc
// and godoc both take a comment's first line or sentence as its synopsis: the
// part C# reads from <summary>. Everything else follows in written order, an
// <example> under rustdoc's and godoc's "# Examples" heading.
func (r *renderer) assemble() string {
	var b strings.Builder
	for _, s := range r.secs {
		if s.name == "summary" {
			b.WriteString(s.b.String() + "\n\n")
		}
	}
	for _, s := range r.secs {
		switch s.name {
		case "summary":
		case "example":
			if strings.TrimSpace(s.b.String()) != "" {
				b.WriteString("\n\n# Examples\n\n" + s.b.String() + "\n\n")
			}
		default:
			b.WriteString(s.b.String() + "\n\n")
		}
	}
	return b.String()
}

type frame struct {
	name, href, cref, lang string
	content                bool
}

// section is one top-level part of a comment: <summary>, <remarks>,
// <example>, ..., or "" for text written outside any of them.
type section struct {
	name string
	b    strings.Builder
}

type renderer struct {
	md    bool
	secs  []*section
	cur   *strings.Builder
	stack []*frame
	lists []string // the type of each open <list>
	code  int      // depth inside <c> or <code>, where Markdown takes text literally
	num   []int    // the next number of each open numbered list
}

func (r *renderer) run(doc string) error {
	dec := xml.NewDecoder(strings.NewReader("<doc>" + doc + "</doc>"))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			r.start(t)
		case xml.EndElement:
			r.end()
		case xml.CharData:
			if len(r.stack) > 0 {
				r.stack[len(r.stack)-1].content = true
			}
			r.text(string(t))
		}
	}
}

func (r *renderer) start(t xml.StartElement) {
	f := &frame{name: strings.ToLower(t.Name.Local)}
	for _, a := range t.Attr {
		switch strings.ToLower(a.Name.Local) {
		case "cref", "name":
			f.cref = a.Value
		case "href":
			f.href = a.Value
		case "langword":
			f.lang = a.Value
		case "type":
			if f.name == "list" {
				f.lang = a.Value
			}
		}
	}
	if len(r.stack) > 0 {
		r.stack[len(r.stack)-1].content = true
	}
	r.stack = append(r.stack, f)

	if len(r.stack) == 2 && sections[f.name] {
		r.open(f.name)
		return
	}
	switch f.name {
	case "summary", "remarks", "returns", "value", "example", "para":
		r.cur.WriteString("\n\n")
	case "code":
		r.cur.WriteString("\n\n")
		if r.md {
			r.cur.WriteString("```text\n")
		} else {
			r.cur.WriteString("\x00")
		}
		r.code++
	case "c":
		if r.md {
			r.cur.WriteString("`")
		}
		r.code++
	case "list":
		r.lists = append(r.lists, f.lang)
		r.num = append(r.num, 1)
		r.cur.WriteString("\n\n")
	case "item", "listheader":
		r.cur.WriteString("\n")
		if len(r.lists) > 0 && r.lists[len(r.lists)-1] == "number" {
			n := &r.num[len(r.num)-1]
			if !r.md {
				r.cur.WriteString("\x01  ")
			}
			r.cur.WriteString(itoa(*n) + ". ")
			*n++
		} else if r.md {
			r.cur.WriteString("- ")
		} else {
			// godoc's list syntax: an indented marker.
			r.cur.WriteString("\x01  - ")
		}
	case "term", "b", "strong":
		if r.md {
			r.cur.WriteString("**")
		}
	case "i", "em":
		if r.md {
			r.cur.WriteString("*")
		}
	case "description":
		if r.cur.Len() > 0 && !strings.HasSuffix(r.cur.String(), "- ") && !strings.HasSuffix(r.cur.String(), ". ") {
			r.cur.WriteString(" — ")
		}
	case "br":
		r.cur.WriteString("\n")
	case "see", "seealso":
		if r.md && f.href != "" {
			r.cur.WriteString("[")
		}
	}
}

func (r *renderer) end() {
	f := r.stack[len(r.stack)-1]
	r.stack = r.stack[:len(r.stack)-1]
	if len(r.stack) == 1 && sections[f.name] {
		r.open("")
		return
	}
	switch f.name {
	case "summary", "remarks", "returns", "value", "example", "para":
		r.cur.WriteString("\n\n")
	case "code":
		r.code--
		if r.md {
			r.cur.WriteString("\n```")
		}
		r.cur.WriteString("\n\n")
	case "c":
		r.code--
		if r.md {
			r.cur.WriteString("`")
		}
	case "list":
		r.lists = r.lists[:len(r.lists)-1]
		r.num = r.num[:len(r.num)-1]
		r.cur.WriteString("\n\n")
	case "term", "b", "strong":
		if r.md {
			r.cur.WriteString("**")
		}
	case "i", "em":
		if r.md {
			r.cur.WriteString("*")
		}
	case "see", "seealso", "paramref", "typeparamref":
		r.reference(f)
	}
}

// reference closes a <see>, <seealso>, <paramref> or <typeparamref>. One with
// no text of its own reads as what it names; one with text reads as the text,
// and in Markdown an href makes it a link.
func (r *renderer) reference(f *frame) {
	switch {
	case f.href != "" && r.md:
		if !f.content {
			r.cur.WriteString(f.href)
		}
		r.cur.WriteString("](" + f.href + ")")
	case f.content:
	case f.href != "":
		r.cur.WriteString(f.href)
	case f.lang != "":
		r.inlineCode(f.lang)
	case f.cref != "" && (f.name == "paramref" || f.name == "typeparamref"):
		r.inlineCode(f.cref)
	case f.cref != "":
		name := refName(f.cref)
		if r.md {
			// An intra-doc link: rustdoc resolves it against what is in
			// scope, and a name it cannot resolve is a warning, not an error.
			r.cur.WriteString("[`" + name + "`]")
		} else {
			r.cur.WriteString(name)
		}
	}
}

func (r *renderer) inlineCode(s string) {
	if r.md {
		r.cur.WriteString("`" + s + "`")
	} else {
		r.cur.WriteString(s)
	}
}

func (r *renderer) text(s string) {
	if !r.md && r.inBlockCode() {
		// godoc's code block is indented text: a tab ahead of every line,
		// which tidy keeps.
		s = strings.ReplaceAll(s, "\n", "\n\x00")
	}
	if r.md && r.code == 0 {
		// Outside a code span Markdown reads `<` as HTML and `&` as an
		// entity, so the decoded text goes back out escaped; inside one it is
		// literal.
		s = escape(s)
	}
	r.cur.WriteString(s)
}

func (r *renderer) inBlockCode() bool {
	for _, f := range r.stack {
		if f.name == "code" {
			return true
		}
	}
	return false
}

// tidy trims each line, keeps one empty line between paragraphs, and drops
// leading and trailing ones. Lines inside a fenced block keep their indent.
func tidy(text string) []string {
	var out []string
	blank, fenced := true, false
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			if fenced {
				// The block's own blank edges are the XML's line breaks, not
				// the code's.
				for out[len(out)-1] == "" {
					out = out[:len(out)-1]
				}
			}
			fenced = !fenced
			out = append(out, strings.TrimSpace(l))
			blank = false
			continue
		}
		if fenced {
			l = strings.TrimRight(l, " \t")
			if l == "" && strings.HasPrefix(out[len(out)-1], "```") {
				continue
			}
			out = append(out, l)
			continue
		}
		if i := strings.IndexByte(l, 0); i >= 0 {
			// A godoc code line, marked by text: indented by one tab.
			if code := strings.TrimSpace(l[i+1:]); code != "" {
				out = append(out, "\t"+strings.TrimRight(l[i+1:], " \t"))
				blank = false
			}
			continue
		}
		if i := strings.IndexByte(l, 1); i >= 0 {
			// A godoc list item, marked by start: its indent is the syntax.
			out = append(out, strings.TrimRight(l[i+1:], " \t"))
			blank = false
			continue
		}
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

// refName is a cref as a reader of another language can use it: no ID prefix
// (`T:`, `M:`, ...), no namespace, and a generic's `{T}` -- XML's spelling of
// `<T>` -- dropped, because the name alone is what resolves.
func refName(cref string) string {
	if len(cref) > 2 && cref[1] == ':' {
		cref = cref[2:]
	}
	if i := strings.IndexAny(cref, "{(<"); i >= 0 {
		cref = cref[:i]
	}
	if i := strings.LastIndexByte(cref, '.'); i >= 0 && i < len(cref)-1 {
		cref = cref[i+1:]
	}
	return cref
}

func escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}
