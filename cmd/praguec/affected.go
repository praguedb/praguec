package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/load"
)

// affected prints the schema files a change reaches: every changed file in the
// set, and every file that imports one, transitively. It is what a release job
// asks before deciding what to rebuild and publish.
//
// File granularity, deliberately. A file that imports a changed one is affected
// even if it uses nothing that changed, because its generated code is built
// against the import's and a release that skips it ships the two out of step.
//
// A changed file that is no longer there still counts. It cannot be loaded, but
// its importers name it by its import key, and a file whose import vanished is
// exactly a file that has to be looked at.
func affected(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("praguec affected", flag.ContinueOnError)
	fl.SetOutput(stderr)
	fl.Usage = func() { fmt.Fprint(stderr, usage) }

	var roots, changed repeated
	fl.Var(&roots, "I", "include root, repeatable")
	fl.Var(&changed, "changed", "a changed file, repeatable; - reads one path per line from stdin")
	since := fl.String("since", "", "git revision to diff the working tree against")
	format := fl.String("format", "text", "output: text (one path per line) or json")
	errFormat := fl.String("error-format", "gcc", "diagnostic format: gcc, msvs or github-actions")
	offline, replace := modFlags(fl)
	if err := fl.Parse(args); err != nil {
		return parseFailed(err)
	}
	ef, ok := diag.ParseFormat(*errFormat)
	if !ok {
		fmt.Fprintf(stderr, "praguec: unknown --error-format %q; praguec has gcc, msvs and github-actions\n", *errFormat)
		return exitUsage
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(stderr, "praguec: unknown --format %q; affected has text and json\n", *format)
		return exitUsage
	}
	if *since == "" && len(changed) == 0 {
		fmt.Fprintln(stderr, "praguec affected: say what changed, with --since <rev> or --changed <file>")
		return exitUsage
	}

	inputs, err := schemaFiles(fl.Args())
	if err != nil {
		fmt.Fprintln(stderr, "praguec:", err)
		return exitUsage
	}
	if len(inputs) == 0 {
		fmt.Fprintf(stderr, "praguec affected: no .prague files to look at\n\n")
		fmt.Fprint(stderr, usage)
		return exitUsage
	}

	var paths []string
	for _, c := range changed {
		if c != "-" {
			paths = append(paths, c)
			continue
		}
		sc := bufio.NewScanner(stdin)
		for sc.Scan() {
			if line := strings.TrimSpace(sc.Text()); line != "" {
				paths = append(paths, line)
			}
		}
		if err := sc.Err(); err != nil {
			fmt.Fprintln(stderr, "praguec: reading stdin:", err)
			return exitUsage
		}
	}
	if *since != "" {
		fromGit, err := gitChanged(*since)
		if err != nil {
			fmt.Fprintln(stderr, "praguec:", err)
			return exitUsage
		}
		paths = append(paths, fromGit...)
	}

	var bag diag.Bag
	res, err := loadSchemas(stderr, inputs, roots, *offline, replace, false, &bag)
	if err != nil {
		return loadFailed(stderr, "praguec:", err)
	}
	// The graph is only as good as the parse. A missing import is expected here
	// -- it is what deleting a schema looks like -- but anything else that
	// failed may have hidden an import, and an under-reported set is the one
	// answer a release job must never get.
	report(stderr, ef, res, &bag)
	for _, d := range bag.All() {
		if d.Severity == diag.Error && d.Code != diag.ImportNotFound {
			return exitDiags
		}
	}

	out := reach(res, paths)
	if *format == "json" {
		b, _ := json.MarshalIndent(struct {
			Version  int      `json:"version"`
			Affected []string `json:"affected"`
		}{1, out}, "", "  ")
		fmt.Fprintf(stdout, "%s\n", b)
		return exitOK
	}
	for _, p := range out {
		fmt.Fprintln(stdout, p)
	}
	return exitOK
}

// reach is the closure: the loaded files among changed, and everything that
// imports one of them, directly or through another affected file. The result is
// the paths as loaded, slash-separated and sorted, so the output diffs cleanly.
func reach(res *load.Result, changed []string) []string {
	type node struct {
		path    string
		keys    []string
		imports []string
	}
	// The set may hold one file under two keys (see load.load); a node is one
	// file, so they fold here.
	byPath := map[string]*node{}
	for key, u := range res.Set {
		abs := canonical(u.Source.Name)
		n := byPath[abs]
		if n == nil {
			n = &node{path: u.Source.Name}
			for _, im := range u.File.Imports {
				n.imports = append(n.imports, check.ImportPath(im.Path))
			}
			byPath[abs] = n
		}
		n.keys = append(n.keys, key)
	}

	roots := make([]string, len(res.Roots))
	for i, r := range res.Roots {
		roots[i] = canonical(r)
	}
	hit := map[string]bool{} // import keys known to be affected
	in := map[*node]bool{}
	for _, c := range changed {
		abs := canonical(c)
		hit[load.Key(roots, abs)] = true
		if n := byPath[abs]; n != nil && !in[n] {
			in[n] = true
			for _, k := range n.keys {
				hit[k] = true
			}
		}
	}
	for grew := true; grew; {
		grew = false
		for _, n := range byPath {
			if in[n] || !slices.ContainsFunc(n.imports, func(k string) bool { return hit[k] }) {
				continue
			}
			in[n], grew = true, true
			for _, k := range n.keys {
				hit[k] = true
			}
		}
	}

	out := make([]string, 0, len(in))
	for n := range in {
		out = append(out, filepath.ToSlash(n.path))
	}
	slices.Sort(out)
	return out
}

// canonical is path absolute and with symlinks resolved, so a path git reports
// and the same file named through a symlinked checkout compare equal; a miss
// here would under-report silently. A file that is gone resolves through its
// directory.
func canonical(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	if dir, err := filepath.EvalSymlinks(filepath.Dir(abs)); err == nil {
		return filepath.Join(dir, filepath.Base(abs))
	}
	return abs
}

// schemaFiles expands each argument: a file as itself, a directory into every
// .prague file under it, in walk order, and a glob into the files it matches.
// A file named twice is taken once.
func schemaFiles(args []string) ([]string, error) {
	var out []string
	for _, a := range args {
		if isGlob(a) {
			if _, err := os.Stat(a); err != nil { // a path that only looks like one stays a path
				m, err := glob(a)
				if err != nil {
					return nil, fmt.Errorf("pattern %q: %w", a, err)
				}
				out = append(out, m...)
				continue
			}
		}
		st, err := os.Stat(a)
		if err != nil {
			return nil, err
		}
		if !st.IsDir() {
			out = append(out, a)
			continue
		}
		err = filepath.WalkDir(a, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(p, ".prague") {
				out = append(out, p)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return dedupe(out), nil
}

// gitChanged lists the files that differ between rev and the working tree, plus
// untracked ones, as paths from the current directory. Renames count as a
// delete and an add, so both names reach their importers. rev may be a range,
// `origin/main...HEAD`, which is what a pull request wants.
func gitChanged(rev string) ([]string, error) {
	git := func(args ...string) (string, error) {
		var out, errb bytes.Buffer
		cmd := exec.Command("git", args...)
		cmd.Stdout, cmd.Stderr = &out, &errb
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(errb.String()))
		}
		return out.String(), nil
	}
	top, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	diffed, err := git("diff", "--name-only", "--no-renames", "-z", rev)
	if err != nil {
		return nil, err
	}
	untracked, err := git("ls-files", "--others", "--exclude-standard", "--full-name", "-z")
	if err != nil {
		return nil, err
	}
	// NUL-separated, so a path with a space in it stays one path.
	var out []string
	for _, p := range strings.Split(diffed+untracked, "\x00") {
		if p != "" {
			out = append(out, filepath.Join(strings.TrimSpace(top), filepath.FromSlash(p)))
		}
	}
	return out, nil
}

// dedupe keeps each path's first occurrence, by its cleaned form, so a file
// a directory and a pattern both reach is loaded once.
func dedupe(paths []string) []string {
	seen := make(map[string]bool, len(paths))
	out := paths[:0]
	for _, p := range paths {
		if c := filepath.Clean(p); !seen[c] {
			seen[c] = true
			out = append(out, p)
		}
	}
	return out
}
