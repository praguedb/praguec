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
}

// Require is one `require <module> <ref>`.
type Require struct {
	Path string
	// Ref is any git ref: a tag (prefixed ones like name/v1.2.0 included), a
	// branch, or a full commit id.
	Ref  string
	Line int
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
	block := false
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
		if block {
			if fields[0] == ")" && len(fields) == 1 {
				block = false
				continue
			}
			if len(fields) != 2 {
				return nil, bad(n, "a require is `<module> <ref>`")
			}
			f.Requires = append(f.Requires, Require{Path: fields[0], Ref: fields[1], Line: n})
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
				block = true
			case len(fields) == 3:
				f.Requires = append(f.Requires, Require{Path: fields[1], Ref: fields[2], Line: n})
			default:
				return nil, bad(n, "a require is `require <module> <ref>`")
			}
		default:
			return nil, bad(n, "unknown directive %q; prague.mod has module, prague and require", fields[0])
		}
	}
	if block {
		return nil, fmt.Errorf("%s: the require block is not closed", path)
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
	switch len(f.Requires) {
	case 0:
	case 1:
		fmt.Fprintf(&b, "\nrequire %s %s\n", f.Requires[0].Path, f.Requires[0].Ref)
	default:
		b.WriteString("\nrequire (\n")
		for _, r := range f.Requires {
			fmt.Fprintf(&b, "\t%s %s\n", r.Path, r.Ref)
		}
		b.WriteString(")\n")
	}
	return b.Bytes()
}

// Write saves f to its Path.
func (f *File) Write() error { return os.WriteFile(f.Path, f.Format(), 0o644) }
