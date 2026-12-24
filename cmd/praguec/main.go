// Command praguec compiles protop schemas.
//
// The compiler is split the way LLVM is: the frontend under internal/syntax
// parses source into an AST, a later checking stage resolves it into one
// schema model, and backends see only that model -- never the source, never
// the AST. Adding a target language is adding a backend, and nothing in the
// frontend learns about it.
//
// This file is the driver: the stage that opens files, decides where output
// goes, and turns a bag of diagnostics into an exit code. Nothing about the
// .NET build is here. Whether praguec runs during an MSBuild build or before
// one is praguedb/praguec#44, unresolved, and a .props or a
// .targets written before that ruling would be a guess at half of it.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/praguedb/praguec/internal/check"
	"github.com/praguedb/praguec/internal/csharp"
	"github.com/praguedb/praguec/internal/csprague1"
	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/golang"
	"github.com/praguedb/praguec/internal/load"
	"github.com/praguedb/praguec/internal/rust"
	"github.com/praguedb/praguec/internal/source"
)

// The exit codes, which are an interface in the same way the diagnostic codes
// are: a build script branches on them.
//
// The distinction that matters is the last two. A diagnostic is not a crash and
// a crash is not a diagnostic: exit 1 means praguec ran, read the schema, and
// has something to say about it, and a CI job should show those lines to the
// author. Exit 2 means praguec never got far enough to have an opinion -- a
// file that is not there, a flag it does not have -- and the fix is to the
// command, not to the schema.
const (
	exitOK    = 0
	exitDiags = 1
	exitUsage = 2
	// exitNotCached is --offline meeting a required module that is not in
	// prague.lock or the cache: nothing is wrong but the timing, and a build
	// host that must never fetch (an IDE's design-time build) can skip
	// quietly on it and let the next real build fetch.
	exitNotCached = 3
)

// version is stamped by the release build (-ldflags "-X main.version=1.2.3").
var version = "dev"

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

const usage = `praguec compiles protop schemas to C#, Go or Rust.

Usage:
        praguec <command> [flags] <file.prague | dir | glob>...

A dir stands for every .prague file under it; a glob such as
'schemas/**/*.prague' is expanded by praguec, ** matching any depth.

Commands:
        generate   parse, check, and write code for the named files
        check      parse and check the named files, writing nothing
        affected   print the files a change reaches: the changed ones and
                   everything importing them, transitively
        breaking   compare the named files against a baseline and report
                   every change that breaks a reader or a consumer
        mod        manage prague.mod: remote modules pinned by git ref
                   (praguec mod for its own usage)
        version    print the praguec version

Flags:
        -I dir             include root to resolve imports against; repeatable,
                           searched in the order given. Defaults to the
                           directory of each named file.
        -o dir             where generate writes (default ".")
        --offline          never fetch a remote module: each must be in
                           prague.lock and the cache (or PRAGUE_OFFLINE=1)
        --replace m=dir    read required module m from a local directory for
                           this run; repeatable
        --lang l           generate: cs (default), cs-prague1, go or rust.
                           cs-prague1 is C# for Prague 1 and MessagePack 4,
                           neither released yet
        --go-package name  generate --lang go: the Go package name (default:
                           the last segment of the first file's namespace,
                           lower-cased)
        --emit mode        generate --lang rust: prague (default, the praguedb
                           crate's caches and attributes) or plain (the types
                           and their wire only, against praguedb without its
                           default features)
        --views            generate: emit views as well as tables (default
                           true; disabling is rust only)
        --error-format f   gcc (default), msvs or github-actions
        --manifest path    generate: write the list of emitted files here
        --since rev        affected: what changed is the git diff from rev to
                           the working tree, plus untracked files; a range
                           (origin/main...HEAD) works
        --changed file     affected: a changed file, repeatable; - reads paths
                           from stdin, one per line
        --format f         affected: text (default, one path per line) or json
        --against rev      breaking: the baseline is the same paths at a git
                           revision (a tag, a branch, HEAD~1)
        --against-dir dir  breaking: the baseline is the same paths under dir
        --format f         breaking: text (default) or json, a report on stdout
        --level l          breaking: source (default, everything) or wire (only
                           what breaks a running reader)

Exit codes:
        0  no errors
        1  the schema has errors; for breaking, something broke
        2  the command or the filesystem does
        3  --offline needs a remote module not yet locked and cached
`

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	switch args[0] {
	case "generate":
		return compile(args[0], args[1:], true, stdout, stderr)
	case "check":
		return compile(args[0], args[1:], false, stdout, stderr)
	case "affected":
		return affected(args[1:], os.Stdin, stdout, stderr)
	case "breaking":
		return breakingCmd(args[1:], stdout, stderr)
	case "mod":
		return modCmd(args[1:], stdout, stderr)
	case "version", "--version":
		fmt.Fprintln(stdout, "praguec", version)
		return exitOK
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return exitOK
	default:
		fmt.Fprintf(stderr, "praguec: unknown command %q\n\n", args[0])
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
}

// parseFailed is the exit code for a flag set's Parse error: success for
// -h and --help, which the flag package reports as flag.ErrHelp once it has
// printed the flags, and a usage error otherwise.
func parseFailed(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	return exitUsage
}

// isHelpFlag reports whether arg is a help flag.
func isHelpFlag(arg string) bool { return arg == "-h" || arg == "--help" || arg == "-help" }

// repeated is a flag that may be given more than once, keeping the order. The
// order is the whole of what -I means, so it cannot be a set.
type repeated []string

func (r *repeated) String() string     { return strings.Join(*r, ", ") }
func (r *repeated) Set(v string) error { *r = append(*r, v); return nil }

// compile runs the pipeline for both commands. `check` is `generate` without
// the writing, and they are one function because anything else would let the
// two drift into checking different things -- which is the one property a
// `check` command has to have.
func compile(name string, args []string, write bool, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("praguec "+name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }

	var roots repeated
	fs.Var(&roots, "I", "include root, repeatable")
	format := fs.String("error-format", "gcc", "diagnostic format: gcc, msvs or github-actions")
	offline, replace := modFlags(fs)
	importsMode := fs.String("imports", "", "generate: which imported declarations to write, none, used or all (default: each require's generate=, else used)")

	// `check` writes nothing, so it does not have -o or --manifest at all.
	// Accepting a flag and then ignoring it is worse than rejecting it: the
	// user who writes `praguec check -o out` believes something was written.
	outDir, manifestPath, lang, goPkg, emitMode, views := new(string), new(string), new(string), new(string), new(string), new(bool)
	if write {
		outDir = fs.String("o", ".", "output directory")
		manifestPath = fs.String("manifest", "", "write the list of emitted files here")
		lang = fs.String("lang", "cs", "target language: cs, cs-prague1 (for the unreleased Prague 1), go or rust")
		goPkg = fs.String("go-package", "", "Go package name for --lang go")
		emitMode = fs.String("emit", "prague", "emission mode: prague (the Prague runtime and its attributes) or plain (generic MessagePack only, --lang rust)")
		views = fs.Bool("views", true, "emit views as well as tables")
	}

	if err := fs.Parse(args); err != nil {
		return parseFailed(err)
	}
	errFormat, ok := diag.ParseFormat(*format)
	if !ok {
		fmt.Fprintf(stderr, "praguec: unknown --error-format %q; praguec has gcc, msvs and github-actions\n", *format)
		return exitUsage
	}
	if write && *lang != "cs" && *lang != "cs-prague1" && *lang != "go" && *lang != "rust" {
		fmt.Fprintf(stderr, "praguec: unknown --lang %q; praguec has cs, cs-prague1, go and rust\n", *lang)
		return exitUsage
	}
	if write && *emitMode != "prague" && *emitMode != "plain" {
		fmt.Fprintf(stderr, "praguec: unknown --emit %q; praguec has prague and plain\n", *emitMode)
		return exitUsage
	}
	if write && *emitMode == "plain" && *lang != "rust" {
		fmt.Fprintf(stderr, "praguec: --emit plain is rust only; cs and go still emit prague\n")
		return exitUsage
	}
	// Plain types are read as much as written, so plain keeps views by
	// default too; a producer that only writes turns them off.
	wantViews := *views
	if write && !wantViews && (*lang != "rust") {
		fmt.Fprintf(stderr, "praguec: --views=false is rust only; cs and go still emit views\n")
		return exitUsage
	}
	if len(fs.Args()) == 0 {
		fmt.Fprintf(stderr, "praguec %s: no input files\n\n", name)
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	// A directory stands for the .prague files under it, as it does for
	// affected and breaking.
	inputs, err := schemaFiles(fs.Args())
	if err != nil {
		fmt.Fprintln(stderr, "praguec:", err)
		return exitUsage
	}
	if len(inputs) == 0 {
		fmt.Fprintf(stderr, "praguec %s: no .prague files under %s\n", name, strings.Join(fs.Args(), ", "))
		return exitUsage
	}

	var bag diag.Bag
	res, err := loadSchemas(stderr, inputs, roots, *offline, replace, false, &bag)
	if err != nil {
		return loadFailed(stderr, "praguec:", err)
	}

	schema := check.CheckWith(res.Set, &bag, check.Options{UniqueForeignKeys: write && *lang == "cs-prague1"})
	report(stderr, errFormat, res, &bag)
	if bag.HasErrors() {
		return exitDiags
	}
	// A warning is reported and does not fail the build. There is no -Werror
	// here; the lint ladder is #16 and open, and inventing half of it in the
	// driver would put the ladder's first rung somewhere #16 cannot move it.
	if !write {
		return exitOK
	}

	if *importsMode != "" && !slices.Contains(importModes, *importsMode) {
		fmt.Fprintf(stderr, "praguec: unknown --imports %q; praguec has none, used and all\n", *importsMode)
		return exitUsage
	}
	decls, files := generated(schema, res, res.Graph != nil, *importsMode)
	var written []string
	switch *lang {
	case "go":
		written, err = emitGo(*outDir, *goPkg, schema, res.Targets, files)
	case "rust":
		written, err = emitRust(*outDir, schema, files, *emitMode == "plain", wantViews)
	case "cs-prague1":
		problems := slices.DeleteFunc(csprague1.Problems(schema), func(p csprague1.Problem) bool { return !decls[p.Decl] })
		for _, p := range problems {
			fmt.Fprintln(stderr, "praguec: error:", p.Text)
		}
		if len(problems) > 0 {
			return exitDiags
		}
		prague1Notes(stderr, schema, decls)
		var units []csharp.Unit
		for _, u := range csprague1.Emit(schema) {
			units = append(units, csharp.Unit{Decl: u.Decl, Client: u.Client, Namespace: u.Namespace, TypeName: u.TypeName, Source: u.Source})
		}
		written, err = emit(*outDir, units, decls, res.Targets)
	default:
		written, err = emit(*outDir, csharp.Emit(schema), decls, res.Targets)
	}
	if err != nil {
		fmt.Fprintln(stderr, "praguec:", err)
		return exitUsage
	}
	if *manifestPath != "" {
		if err := writeManifest(*manifestPath, written); err != nil {
			fmt.Fprintln(stderr, "praguec:", err)
			return exitUsage
		}
	}
	for _, p := range written {
		fmt.Fprintln(stdout, p)
	}
	return exitOK
}

// report prints every diagnostic in the bag to stderr.
//
// The fallback file is only ever reached by a diagnostic that names no file of
// its own, and after the loader there are none: it stamps each parse. It is
// passed because Render takes one, and it is taken from the set rather than
// invented so that it is a real file if it is ever used.
func report(w io.Writer, format diag.Format, res *load.Result, bag *diag.Bag) {
	if bag.Len() == 0 {
		return
	}
	var fallback *source.File
	for _, key := range res.Targets {
		if u, ok := res.Set[key]; ok {
			fallback = u.Source
			break
		}
	}
	if fallback == nil {
		return
	}
	fmt.Fprintln(w, diag.RenderAllAs(format, fallback, bag))
}

// prague1Notes says on stderr that Prague 1 is not released yet, and which of
// the schema's wishes the output leaves out.
func prague1Notes(w io.Writer, schema *check.Schema, decls map[*check.Decl]bool) {
	fmt.Fprintln(w, "praguec: note: --lang cs-prague1 is for Prague 1, which is not released yet")
	for _, f := range schema.Files {
		for _, d := range f.Decls {
			if !decls[d] {
				continue
			}
			for _, m := range csprague1.SkippedIndexes(d) {
				fmt.Fprintf(w, "praguec: note: %s.%s: its [index] is not written, because Prague has no such index over this type\n", d.Name, m.Name)
			}
			// The join from the target back to d is a method for the target's
			// cache, so a run without the target leaves it out.
			for _, m := range d.Members {
				for _, r := range m.Relations {
					if r.Join != nil && !decls[r.Join] {
						fmt.Fprintf(w, "praguec: note: %s.%s: %s is not generated in this run, so its cache has no join back to %s; the join from %s to it is written\n", d.Name, m.Name, r.Join.Name, d.Name, d.Name)
					}
				}
			}
			for _, m := range csprague1.LostDefaults(d) {
				fmt.Fprintf(w, "praguec: note: %s.%s: a message without this member reads as zero or null, not as its [default], because %s names a MessagePackFormatter\n", d.Name, m.Name, d.Name)
			}
		}
	}
}

// emit writes the C# for the target files and returns the paths it wrote, in
// the order it wrote them.
//
// Only the targets. A file that is in the set because something imported it was
// read to make sense of the ones that were named, and writing it would mean
// `praguec generate one.prague` rewriting files the user did not mention.
//
// The file name is <TypeName>.cs, flat under -o, and it is provisional. Whether
// a declaration gets its own file, what a generated file's banner says, and who
// owns the output directory are #25 Q1-Q4 and human-in-the-loop; what is *not*
// open is the constraint underneath them, which this milestone does hold to:
// the name must not end .g.cs or .generated.cs, the path must not run through
// obj/, bin/ or Generated/, and the first 500 bytes must not contain
// "auto-generated". See TestEmittedFilesAreVisibleToTheDownstreamGenerator.
func emit(dir string, units []csharp.Unit, decls map[*check.Decl]bool, targets []string) ([]string, error) {
	var written []string
	by := make(map[string]string)
	for _, u := range units {
		// A client is the named file's own registration, and never an
		// imported file's: what an import reads is that file's consumer's.
		if u.Client != nil {
			if !slices.Contains(targets, u.Client.File.Path) {
				continue
			}
		} else if !decls[u.Decl] {
			continue
		}
		path := filepath.Join(dir, u.TypeName+".cs")
		// Flat output makes two declarations of one name in two namespaces one
		// file. Which of the two survives is not a thing to decide quietly:
		// the layout that would avoid the collision is #25's to choose, and
		// until it does, the collision is an error and not a coin toss.
		if prev, clash := by[path]; clash {
			return nil, fmt.Errorf("%s and %s would both be written to %s; "+
				"the output layout is praguedb/praguec#25 and does not yet separate them",
				prev, u.Namespace+"."+u.TypeName, path)
		}
		by[path] = u.Namespace + "." + u.TypeName

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, []byte(u.Source), 0o644); err != nil {
			return nil, err
		}
		written = append(written, path)
	}
	if len(written) == 0 {
		return nil, errors.New("nothing to write: the named files declare nothing")
	}
	sort.Strings(written)
	return written, nil
}

// emitGo writes one .go file per file it is given, all in one package. A Go
// package is a directory, so every file lands in -o under the same package
// clause, the package named after the first target's namespace; an imported
// file is written whole when generated selected any of its declarations.
func emitGo(dir, pkg string, schema *check.Schema, targets []string, want map[string]bool) ([]string, error) {
	if pkg == "" {
		for _, f := range schema.Files {
			if slices.Contains(targets, f.Path) {
				pkg = goPackageName(f.Namespace)
				break
			}
		}
	}
	units, err := golang.Emit(schema, pkg, func(f *check.File) bool { return want[f.Path] })
	if err != nil {
		return nil, err
	}
	files := make(map[string]string, len(units))
	for _, u := range units {
		files[u.Name] = u.Source
	}
	return writeFiles(dir, files)
}

// emitRust writes one .rs module file per file it is given, flat under -o.
// The files are sibling modules: the crate declares them (`mod catalog;`) and
// a file reaches what it imports through `super::<module>`, so an imported
// file is written whole when generated selected any of its declarations.
// Plain emits the types and their wire only, against praguedb's wire module;
// the default emits the praguedb crate's caches as well.
func emitRust(dir string, schema *check.Schema, want map[string]bool, plain, views bool) ([]string, error) {
	units, err := rust.Emit(schema, func(f *check.File) bool { return want[f.Path] }, plain, views)
	if err != nil {
		return nil, err
	}
	files := make(map[string]string, len(units))
	for _, u := range units {
		if prev, clash := files[u.Name]; clash && prev != u.Source {
			return nil, fmt.Errorf("two target files would both be written to %s", u.Name)
		}
		files[u.Name] = u.Source
	}
	return writeFiles(dir, files)
}

// writeFiles writes name -> source under dir and returns the paths, sorted.
func writeFiles(dir string, files map[string]string) ([]string, error) {
	if len(files) == 0 {
		return nil, errors.New("nothing to write: the named files declare nothing")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var written []string
	for name, src := range files {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			return nil, err
		}
		written = append(written, p)
	}
	sort.Strings(written)
	return written, nil
}

// goPackageName is a namespace's last segment, lower-cased: the Go convention
// for a package named after the directory it lives in.
func goPackageName(ns string) string {
	if i := strings.LastIndex(ns, "."); i >= 0 {
		ns = ns[i+1:]
	}
	return strings.ToLower(ns)
}
