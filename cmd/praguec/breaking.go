package main

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/praguedb/praguec/internal/breaking"
	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/load"
)

// breakingCmd compares the named schemas against a baseline -- the same paths
// at a git revision, or under another directory -- and reports every change
// that breaks a running reader or a consumer's compile. It is `buf breaking`:
// exit 0 when nothing broke, 1 when something did.
func breakingCmd(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("praguec breaking", flag.ContinueOnError)
	fl.SetOutput(stderr)
	fl.Usage = func() { fmt.Fprint(stderr, usage) }

	var roots repeated
	fl.Var(&roots, "I", "include root, repeatable")
	against := fl.String("against", "", "git revision holding the baseline")
	againstDir := fl.String("against-dir", "", "directory holding the baseline, laid out as the working directory is")
	levelFlag := fl.String("level", "source", "what to report: source (everything) or wire (what breaks a running reader)")
	format := fl.String("format", "text", "text (diagnostics on stderr) or json (a report on stdout)")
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
	level, ok := breaking.ParseLevel(*levelFlag)
	if !ok {
		fmt.Fprintf(stderr, "praguec: unknown --level %q; breaking has source and wire\n", *levelFlag)
		return exitUsage
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(stderr, "praguec: unknown --format %q; breaking has text and json\n", *format)
		return exitUsage
	}
	if (*against == "") == (*againstDir == "") {
		fmt.Fprintln(stderr, "praguec breaking: name the baseline with exactly one of --against <rev> or --against-dir <dir>")
		return exitUsage
	}
	if len(fl.Args()) == 0 {
		fmt.Fprintf(stderr, "praguec breaking: no input files\n\n")
		fmt.Fprint(stderr, usage)
		return exitUsage
	}

	// The version: what is on disk now.
	inputs, err := schemaFiles(fl.Args())
	if err != nil {
		fmt.Fprintln(stderr, "praguec:", err)
		return exitUsage
	}
	var bag diag.Bag
	res, err := loadSchemas(stderr, inputs, roots, *offline, replace, false, &bag)
	if err != nil {
		return loadFailed(stderr, "praguec:", err)
	}
	cur := check.Check(res.Set, &bag)
	if bag.HasErrors() {
		report(stderr, ef, res, &bag)
		return exitDiags
	}

	// The baseline: the same paths, under base.
	base, from, label, cleanup, err := baseline(*against, *againstDir)
	if err != nil {
		fmt.Fprintln(stderr, "praguec:", err)
		return exitUsage
	}
	defer cleanup()
	move := func(p string) (string, bool) {
		if _, err := os.Stat(p); err != nil && isGlob(p) {
			// A pattern moves by its literal prefix and is matched again
			// in the baseline, where it may match other files or none.
			dir, rest := splitGlob(p)
			rel, err := filepath.Rel(from, canonical(dir))
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return "", false
			}
			return filepath.Join(base, rel, filepath.FromSlash(rest)), true
		}
		rel, err := filepath.Rel(from, canonical(p))
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", false
		}
		moved := filepath.Join(base, rel)
		_, err = os.Stat(moved)
		return moved, err == nil
	}
	var oldArgs, oldRoots []string
	for _, a := range fl.Args() {
		if m, ok := move(a); ok {
			oldArgs = append(oldArgs, m)
		}
	}
	for _, r := range roots {
		if m, ok := move(r); ok {
			oldRoots = append(oldRoots, m)
		}
	}

	var was *check.Schema
	var baseBag diag.Bag
	var baseRes *load.Result
	if oldInputs, err := schemaFiles(oldArgs); err == nil && len(oldInputs) > 0 {
		// The baseline resolves through its own prague.mod and lock, as it
		// was at the revision, and writes nothing.
		baseRes, err = loadSchemas(stderr, oldInputs, oldRoots, *offline, replace, true, &baseBag)
		if err != nil {
			return loadFailed(stderr, "praguec: baseline:", err)
		}
		// A baseline diagnostic names the file as it was: at the revision,
		// "schemas/a.prague@v1.2.0" rather than a temporary directory; under
		// --against-dir, its path there.
		for _, u := range baseRes.Set {
			rel, err := filepath.Rel(base, u.Source.Name)
			switch {
			case err != nil:
			case *against != "":
				u.Source.Name = filepath.ToSlash(rel) + "@" + label
			default:
				u.Source.Name = filepath.ToSlash(filepath.Join(*againstDir, rel))
			}
		}
		was = check.CheckWith(baseRes.Set, &baseBag, check.Options{Baseline: true})
		if baseBag.HasErrors() {
			fmt.Fprintf(stderr, "praguec: the baseline at %s does not check:\n", label)
			report(stderr, ef, baseRes, &baseBag)
			return exitDiags
		}
	}

	var out diag.Bag
	breaking.Compare(was, cur, level, &out)
	if *format == "json" {
		changes := breaking.Changes(was, cur)
		breaking.SortChanges(changes)
		if err := writeBreakingJSON(stdout, label, &out, changes); err != nil {
			fmt.Fprintln(stderr, "praguec:", err)
			return exitUsage
		}
	} else {
		report(stderr, ef, res, &out)
	}
	if out.Len() == 0 {
		return exitOK
	}
	return exitDiags
}

// breakingReport is --format json: what a release script reads to choose the
// bump without parsing text. Wire is true when any break is a wire break.
// Changes are the differences that break nobody, and Schema is true when any
// of them touches a declaration rather than a doc alone -- so breaks mean a
// major, Schema a minor, and neither a patch: comments and layout never reach
// the model, and a doc change alone is "doc".
type breakingReport struct {
	Version int           `json:"version"`
	Against string        `json:"against"`
	Wire    bool          `json:"wire"`
	Schema  bool          `json:"schema"`
	Breaks  []breakEntry  `json:"breaks"`
	Changes []changeEntry `json:"changes"`
}

type changeEntry struct {
	Kind    string `json:"kind"`
	Level   string `json:"level"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Message string `json:"message"`
}

type breakEntry struct {
	Code    string `json:"code"`
	Level   string `json:"level"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Message string `json:"message"`
}

func writeBreakingJSON(w io.Writer, against string, bag *diag.Bag, changes []breaking.Change) error {
	r := breakingReport{Version: 1, Against: against, Breaks: []breakEntry{}, Changes: []changeEntry{}}
	for _, c := range changes {
		p := c.File.Position(c.Span.Start)
		r.Changes = append(r.Changes, changeEntry{Kind: c.Kind, Level: string(c.Level), File: p.File, Line: p.Line, Column: p.Column, Message: c.Message})
		if c.Level == breaking.SchemaChange {
			r.Schema = true
		}
	}
	for _, d := range bag.All() {
		e := breakEntry{Code: d.Code.String(), Level: "source", Message: d.Message}
		if breaking.IsWire(d.Code) {
			e.Level = "wire"
			r.Wire = true
		}
		if d.File != nil {
			p := d.File.Position(d.Span.Start)
			e.File, e.Line, e.Column = p.File, p.Line, p.Column
		}
		r.Breaks = append(r.Breaks, e)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

// baseline makes the baseline readable as a directory. It returns that
// directory, the directory the current paths are relative to, a label for
// messages, and a cleanup. A git revision is extracted with `git archive`, so
// nothing in the working tree or the index is touched.
func baseline(rev, dir string) (base, from, label string, cleanup func(), err error) {
	cleanup = func() {}
	if dir != "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", "", "", cleanup, err
		}
		return dir, canonical(cwd), dir, cleanup, nil
	}
	top, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", "", "", cleanup, errors.New("--against needs a git working tree")
	}
	tmp, err := os.MkdirTemp("", "praguec-breaking-")
	if err != nil {
		return "", "", "", cleanup, err
	}
	cleanup = func() { os.RemoveAll(tmp) }
	var archive, errb bytes.Buffer
	cmd := exec.Command("git", "-C", strings.TrimSpace(string(top)), "archive", "--format=tar", rev)
	cmd.Stdout, cmd.Stderr = &archive, &errb
	if err := cmd.Run(); err != nil {
		return "", "", "", cleanup, fmt.Errorf("git archive %s: %s", rev, strings.TrimSpace(errb.String()))
	}
	if err := untar(&archive, tmp); err != nil {
		return "", "", "", cleanup, err
	}
	return tmp, canonical(strings.TrimSpace(string(top))), rev, cleanup, nil
}

// untar writes the regular files of a tar stream under dir, refusing any entry
// that would land outside it.
func untar(r io.Reader, dir string) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		p := filepath.Join(dir, filepath.FromSlash(h.Name))
		if rel, err := filepath.Rel(dir, p); err != nil || strings.HasPrefix(rel, "..") {
			return fmt.Errorf("git archive: entry %q escapes the baseline", h.Name)
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		f, err := os.Create(p)
		if err != nil {
			return err
		}
		_, err = io.Copy(f, tr)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
}
