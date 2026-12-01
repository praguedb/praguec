// Package mod resolves a schema module's remote dependencies: the
// require lines of its prague.mod, each a module path pinned to a git ref,
// fetched into a cache and recorded in prague.lock (praguedb/praguec#31).
//
// A module path is a git repository and, optionally, a directory inside it:
// github.com/org/repo/schemas. An import whose string starts with a required
// module's path resolves inside that module, so the import line names the
// module and the file and prague.mod alone names the version -- Go's split,
// which keeps a version bump to one line.
package mod

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// FileName is the manifest, found by walking up from a schema file the way
// go.mod is.
const FileName = "prague.mod"

// File is a parsed prague.mod.
type File struct {
	// Path is where the file was read from.
	Path string

	// Module is this module's own path, for whoever requires it. Optional: a
	// consumer that nothing depends on need not have one.
	Module string

	// Prague is the protop revision the module is written in.
	Prague int

	Requires []Require

	// Replaces point a module at a directory on this machine, for a consumer
	// tested against a producer's unpushed checkout. As with Go, only the
	// root prague.mod's apply; a fetched module's are ignored.
	Replaces []Replace

	// Publishes are the repository's published schema folders. One
	// prague.mod sits at the root of a repository, its module line naming the
	// repository, and each `publish <dir>` is the module <Module>/<dir>,
	// versioned on its own by the tags <dir>/vX.Y.Z (`publish .` is <Module>
	// itself, tagged vX.Y.Z). The file's requires are every published
	// module's dependencies.
	Publishes []Publish
}

// Publish is one `publish <dir>`.
type Publish struct {
	Dir  string
	Line int
}

// PublishedPath is the module path of the folder p publishes.
func (f *File) PublishedPath(p Publish) string {
	if p.Dir == "." {
		return f.Module
	}
	return f.Module + "/" + p.Dir
}

// Publishes reports whether f publishes dir, a slash path from the
// repository's root ("" or "." for the root itself).
func (f *File) PublishesDir(dir string) bool {
	if dir == "" {
		dir = "."
	}
	return slices.ContainsFunc(f.Publishes, func(p Publish) bool { return p.Dir == dir })
}

// publishDir checks a published folder: a slash path inside the repository,
// or `.` for its root.
func publishDir(dir string) error {
	if dir == "." {
		return nil
	}
	for _, s := range strings.Split(dir, "/") {
		if s == "" || s == "." || s == ".." {
			return fmt.Errorf("%q: a published folder is a path inside the repository, as schemas/platform, or `.`", dir)
		}
	}
	return nil
}

// Replace is one `replace <module> => <dir>`.
type Replace struct {
	Path string
	// Dir is as written: absolute, or relative to the prague.mod (and then
	// starting with ./ or ../, so it cannot be mistaken for a module path).
	Dir  string
	Line int
}

// ReplaceDir is r's directory, resolved against the prague.mod.
func (f *File) ReplaceDir(r Replace) string {
	if filepath.IsAbs(r.Dir) {
		return filepath.Clean(r.Dir)
	}
	abs, _ := filepath.Abs(filepath.Join(f.Dir(), filepath.FromSlash(r.Dir)))
	return abs
}

// replace reads `<module> => <dir>`.
func replace(fields []string, n int) (Replace, error) {
	if len(fields) != 3 || fields[1] != "=>" {
		return Replace{}, fmt.Errorf("a replace is `replace <module> => <dir>`")
	}
	dir := fields[2]
	if !filepath.IsAbs(dir) && !strings.HasPrefix(dir, "./") && !strings.HasPrefix(dir, "../") {
		return Replace{}, fmt.Errorf("%q: a replace points at a directory, written absolute or starting with ./ or ../", dir)
	}
	return Replace{Path: fields[0], Dir: dir, Line: n}, nil
}

// Require is one `require <module> <ref>`.
type Require struct {
	Path string
	// Ref is any git ref: a tag (prefixed ones like name/v1.2.0 included), a
	// branch, or a full commit id.
	Ref string
	// Generate is the require's `generate=none|used|all`, empty for the
	// default: which of the module's declarations `praguec generate` writes.
	Generate string
	Line     int
}

// Directives are prague.mod's directive words, the closed set the parser
// reads; the editor grammars copy it.
var Directives = []string{"module", "prague", "publish", "replace", "require"}

// GenerateModes are the values of a require's generate=.
var GenerateModes = []string{"none", "used", "all"}

// require reads `<module> <ref> [generate=<mode>]`.
func require(fields []string, n int) (Require, error) {
	r := Require{Path: fields[0], Ref: fields[1], Line: n}
	for _, opt := range fields[2:] {
		mode, ok := strings.CutPrefix(opt, "generate=")
		if !ok || !slices.Contains(GenerateModes, mode) {
			return r, fmt.Errorf("%q: a require takes generate=none, generate=used or generate=all", opt)
		}
		r.Generate = mode
	}
	return r, nil
}

// Dir is the directory the module's paths are relative to.
func (f *File) Dir() string { return filepath.Dir(f.Path) }

// Find walks up from dir to the nearest prague.mod, and returns "" when
// there is none: a schema directory without one has no remote dependencies.
func Find(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		p := filepath.Join(dir, FileName)
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
			return p, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
}

// Read parses the prague.mod at path.
func Read(path string) (*File, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(path, text)
}

// Parse reads prague.mod text: `module`, `prague` and `require` lines, the
// last also as a `require ( ... )` block; `//` starts a comment.
func Parse(path string, text []byte) (*File, error) {
	f := &File{Path: path}
	bad := func(n int, format string, args ...any) error {
		return fmt.Errorf("%s:%d: %s", path, n, fmt.Sprintf(format, args...))
	}
	block := "" // the directive a ( ... ) block is open for
	sc := bufio.NewScanner(bytes.NewReader(text))
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if block == "publish" {
			if fields[0] == ")" && len(fields) == 1 {
				block = ""
				continue
			}
			if len(fields) != 1 {
				return nil, bad(n, "a publish is `publish <dir>`")
			}
			if err := publishDir(fields[0]); err != nil {
				return nil, bad(n, "%v", err)
			}
			f.Publishes = append(f.Publishes, Publish{Dir: fields[0], Line: n})
			continue
		}
		if block == "replace" {
			if fields[0] == ")" && len(fields) == 1 {
				block = ""
				continue
			}
			r, err := replace(fields, n)
			if err != nil {
				return nil, bad(n, "%v", err)
			}
			f.Replaces = append(f.Replaces, r)
			continue
		}
		if block == "require" {
			if fields[0] == ")" && len(fields) == 1 {
				block = ""
				continue
			}
			if len(fields) < 2 || len(fields) > 3 {
				return nil, bad(n, "a require is `<module> <ref> [generate=<mode>]`")
			}
			r, err := require(fields, n)
			if err != nil {
				return nil, bad(n, "%v", err)
			}
			f.Requires = append(f.Requires, r)
			continue
		}
		switch fields[0] {
		case "module":
			if len(fields) != 2 || f.Module != "" {
				return nil, bad(n, "`module` is written once, as `module <path>`")
			}
			f.Module = fields[1]
		case "prague":
			v, err := strconv.Atoi(strings.Join(fields[1:], ""))
			if len(fields) != 2 || err != nil || v < 1 || f.Prague != 0 {
				return nil, bad(n, "`prague` is written once, as `prague <revision>`")
			}
			f.Prague = v
		case "require":
			switch {
			case len(fields) == 2 && fields[1] == "(":
				block = "require"
			case len(fields) == 3 || len(fields) == 4:
				r, err := require(fields[1:], n)
				if err != nil {
					return nil, bad(n, "%v", err)
				}
				f.Requires = append(f.Requires, r)
			default:
				return nil, bad(n, "a require is `require <module> <ref> [generate=<mode>]`")
			}
		case "publish":
			if len(fields) == 2 && fields[1] == "(" {
				block = "publish"
				continue
			}
			if len(fields) != 2 {
				return nil, bad(n, "a publish is `publish <dir>`")
			}
			if err := publishDir(fields[1]); err != nil {
				return nil, bad(n, "%v", err)
			}
			f.Publishes = append(f.Publishes, Publish{Dir: fields[1], Line: n})
		case "replace":
			if len(fields) == 2 && fields[1] == "(" {
				block = "replace"
				continue
			}
			r, err := replace(fields[1:], n)
			if err != nil {
				return nil, bad(n, "%v", err)
			}
			f.Replaces = append(f.Replaces, r)
		default:
			return nil, bad(n, "unknown directive %q; prague.mod has %s", fields[0], strings.Join(Directives, ", "))
		}
	}
	if block != "" {
		return nil, fmt.Errorf("%s: the %s block is not closed", path, block)
	}
	published := map[string]int{}
	for _, p := range f.Publishes {
		if f.Module == "" {
			return nil, bad(p.Line, "a publish needs the module line naming the repository, as `module github.com/<org>/<repo>`")
		}
		if at, dup := published[p.Dir]; dup {
			return nil, bad(p.Line, "%s is already published at line %d", p.Dir, at)
		}
		published[p.Dir] = p.Line
	}
	for _, p := range f.Publishes {
		for _, q := range f.Publishes {
			if p.Dir != q.Dir && (p.Dir == "." || strings.HasPrefix(q.Dir+"/", p.Dir+"/")) {
				return nil, bad(q.Line, "%s is inside the published folder %s; published folders do not nest", q.Dir, p.Dir)
			}
		}
	}
	replaced := map[string]int{}
	for _, r := range f.Replaces {
		if err := checkPath(r.Path); err != nil {
			return nil, bad(r.Line, "%v", err)
		}
		if at, dup := replaced[r.Path]; dup {
			return nil, bad(r.Line, "%s is already replaced at line %d", r.Path, at)
		}
		replaced[r.Path] = r.Line
	}
	seen := map[string]int{}
	for _, r := range f.Requires {
		if err := checkPath(r.Path); err != nil {
			return nil, bad(r.Line, "%v", err)
		}
		if at, dup := seen[r.Path]; dup {
			return nil, bad(r.Line, "%s is already required at line %d", r.Path, at)
		}
		seen[r.Path] = r.Line
	}
	return f, sc.Err()
}

// checkPath rejects what cannot be a module path: it starts with a host, and
// holds no empty, `.` or `..` segment.
func checkPath(p string) error {
	segs := strings.Split(p, "/")
	if len(segs) < 2 || !strings.Contains(segs[0], ".") {
		return fmt.Errorf("%q is not a module path; one starts with a host, as in github.com/org/repo", p)
	}
	for _, s := range segs {
		if s == "" || s == "." || s == ".." {
			return fmt.Errorf("%q is not a module path", p)
		}
	}
	return nil
}

// Format renders f as prague.mod text, requires in one block.
func (f *File) Format() []byte {
	var b bytes.Buffer
	if f.Module != "" {
		fmt.Fprintf(&b, "module %s\n\n", f.Module)
	}
	rev := f.Prague
	if rev == 0 {
		rev = 1
	}
	fmt.Fprintf(&b, "prague %d\n", rev)
	switch len(f.Publishes) {
	case 0:
	case 1:
		fmt.Fprintf(&b, "\npublish %s\n", f.Publishes[0].Dir)
	default:
		b.WriteString("\npublish (\n")
		for _, p := range f.Publishes {
			fmt.Fprintf(&b, "\t%s\n", p.Dir)
		}
		b.WriteString(")\n")
	}
	switch len(f.Requires) {
	case 0:
	case 1:
		fmt.Fprintf(&b, "\nrequire %s\n", f.Requires[0])
	default:
		b.WriteString("\nrequire (\n")
		for _, r := range f.Requires {
			fmt.Fprintf(&b, "\t%s\n", r)
		}
		b.WriteString(")\n")
	}
	switch len(f.Replaces) {
	case 0:
	case 1:
		fmt.Fprintf(&b, "\nreplace %s => %s\n", f.Replaces[0].Path, f.Replaces[0].Dir)
	default:
		b.WriteString("\nreplace (\n")
		for _, r := range f.Replaces {
			fmt.Fprintf(&b, "\t%s => %s\n", r.Path, r.Dir)
		}
		b.WriteString(")\n")
	}
	return b.Bytes()
}

// String is the require as prague.mod writes it, without the keyword.
func (r Require) String() string {
	if r.Generate != "" {
		return r.Path + " " + r.Ref + " generate=" + r.Generate
	}
	return r.Path + " " + r.Ref
}

// Write saves f to its Path.
func (f *File) Write() error { return os.WriteFile(f.Path, f.Format(), 0o644) }
