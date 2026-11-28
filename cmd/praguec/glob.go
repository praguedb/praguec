package main

import (
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

// isGlob says whether an argument is a pattern rather than a path: it holds
// one of path.Match's metacharacters.
func isGlob(p string) bool { return strings.ContainsAny(p, "*?[") }

// splitGlob splits a pattern at its first segment holding a metacharacter:
// the literal directory to walk, and the pattern below it, slash-separated.
// `schemas/**/*.prague` is `schemas` and `**/*.prague`.
func splitGlob(pattern string) (base, rest string) {
	segs := strings.Split(filepath.ToSlash(pattern), "/")
	for i, s := range segs {
		if isGlob(s) {
			base = strings.Join(segs[:i], "/")
			if base == "" && strings.HasPrefix(pattern, "/") {
				base = "/"
			} else if base == "" {
				base = "."
			}
			return filepath.FromSlash(base), strings.Join(segs[i:], "/")
		}
	}
	return pattern, ""
}

// glob expands a pattern to the files it matches, in walk order. A segment
// is matched as path.Match matches it, and `**` matches any number of
// directories, none included, so `schemas/**/*.prague` takes
// `schemas/a.prague` as well as `schemas/x/y/b.prague`. Shells expand most
// patterns themselves; this is for the ones they do not -- a quoted pattern,
// bash without globstar, Windows -- so that a pattern means the same
// everywhere. A pattern matching nothing gives nothing, not an error.
func glob(pattern string) ([]string, error) {
	base, rest := splitGlob(pattern)
	want := strings.Split(rest, "/")
	if _, err := path.Match(rest, ""); err != nil {
		return nil, err // a malformed pattern, such as an unclosed [
	}
	var out []string
	err := filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == base {
				return fs.SkipAll // no such base: nothing matches
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(base, p)
		if err != nil {
			return err
		}
		if matchSegments(want, strings.Split(filepath.ToSlash(rel), "/")) {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

func matchSegments(pat, name []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			for i := 0; i <= len(name); i++ {
				if matchSegments(pat[1:], name[i:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 {
			return false
		}
		if ok, _ := path.Match(pat[0], name[0]); !ok {
			return false
		}
		pat, name = pat[1:], name[1:]
	}
	return len(name) == 0
}
