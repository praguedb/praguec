package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/mod"
	"github.com/praguedb/praguec/internal/source"
	"github.com/praguedb/praguec/internal/syntax"
)

const modUsage = `praguec mod manages prague.mod, the remote modules a schema directory requires.

Usage:
        praguec mod init [module-path]       write prague.mod in the current directory
        praguec mod require <module> <ref>   add or change a require, fetch it, lock it
        praguec mod download [-update]       fetch every required module into the cache;
                                             -update follows refs that moved
        praguec mod tidy                     drop requires no schema imports

A module path is a git repository and a directory in it, github.com/org/repo/schemas;
off github.com, gitlab.com and bitbucket.org, a .git segment ends the repository.
An import names the module and the file, import "github.com/org/repo/schemas/show.prague";,
and prague.mod names the version. prague.lock pins each ref to a commit and a content hash.
The cache is $PRAGUE_MODCACHE, or praguec/mod in the user cache directory.
replace <module> => ../dir in prague.mod reads a module from a local checkout instead,
unfetched and unlocked.
`

func modCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, modUsage)
		return exitUsage
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, "praguec mod:", err)
		return exitUsage
	}
	switch args[0] {
	case "init":
		if len(args) > 2 {
			fmt.Fprint(stderr, modUsage)
			return exitUsage
		}
		if _, err := os.Stat(mod.FileName); err == nil {
			return fail(errors.New(mod.FileName + " already exists"))
		}
		f := &mod.File{Path: mod.FileName, Prague: 1}
		if len(args) == 2 {
			f.Module = args[1]
		}
		if err := f.Write(); err != nil {
			return fail(err)
		}
		fmt.Fprintln(stdout, "praguec: wrote", mod.FileName)
		return exitOK
	case "require":
		if len(args) != 3 {
			fmt.Fprint(stderr, modUsage)
			return exitUsage
		}
		f, err := modFile()
		if err != nil {
			return fail(err)
		}
		i := slices.IndexFunc(f.Requires, func(r mod.Require) bool { return r.Path == args[1] })
		if i >= 0 {
			f.Requires[i].Ref = args[2]
		} else {
			f.Requires = append(f.Requires, mod.Require{Path: args[1], Ref: args[2]})
		}
		// Parse what is about to be written, which checks the module path.
		if _, err := mod.Parse(f.Path, f.Format()); err != nil {
			return fail(err)
		}
		if g, err := mod.Resolve(f, mod.Options{}); err != nil {
			return fail(err)
		} else {
			lockNote(stderr, f, g)
		}
		if err := f.Write(); err != nil {
			return fail(err)
		}
		fmt.Fprintf(stdout, "praguec: require %s %s\n", args[1], args[2])
		return exitOK
	case "download":
		fl := flag.NewFlagSet("mod download", flag.ContinueOnError)
		fl.SetOutput(stderr)
		update := fl.Bool("update", false, "re-resolve every ref, following tags that moved")
		if err := fl.Parse(args[1:]); err != nil || fl.NArg() > 0 {
			return exitUsage
		}
		f, err := modFile()
		if err != nil {
			return fail(err)
		}
		g, err := mod.Resolve(f, mod.Options{Update: *update})
		if err != nil {
			return fail(err)
		}
		lockNote(stderr, f, g)
		for _, m := range g.Modules {
			fmt.Fprintf(stdout, "%s %s %s\n", m.Path, m.Ref, m.Commit)
		}
		return exitOK
	case "tidy":
		if len(args) != 1 {
			fmt.Fprint(stderr, modUsage)
			return exitUsage
		}
		f, err := modFile()
		if err != nil {
			return fail(err)
		}
		imports, err := moduleImports(f.Dir())
		if err != nil {
			return fail(err)
		}
		var kept []mod.Require
		for _, r := range f.Requires {
			if slices.ContainsFunc(imports, func(im string) bool { return strings.HasPrefix(im, r.Path+"/") }) {
				kept = append(kept, r)
			} else {
				fmt.Fprintf(stdout, "praguec: dropped %s %s, which nothing imports\n", r.Path, r.Ref)
			}
		}
		var missing []string
		for _, im := range imports {
			if looksRemote(im) && !slices.ContainsFunc(kept, func(r mod.Require) bool { return strings.HasPrefix(im, r.Path+"/") }) {
				missing = append(missing, im)
			}
		}
		f.Requires = kept
		if err := f.Write(); err != nil {
			return fail(err)
		}
		if g, err := mod.Resolve(f, mod.Options{}); err != nil {
			return fail(err)
		} else {
			lockNote(stderr, f, g)
		}
		if len(missing) > 0 {
			for _, im := range slices.Compact(missing) {
				fmt.Fprintf(stderr, "praguec mod: %q is in no required module; add one with `praguec mod require <module> <ref>`\n", im)
			}
			return exitDiags
		}
		return exitOK
	}
	fmt.Fprint(stderr, modUsage)
	return exitUsage
}

// modFile is the prague.mod above the working directory.
func modFile() (*mod.File, error) {
	path, err := mod.Find(".")
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, errors.New("no prague.mod here or above; write one with `praguec mod init`")
	}
	return mod.Read(path)
}

// moduleImports is every import string of every .prague file under dir, a
// nested module's files excepted, sorted.
func moduleImports(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != dir {
			if _, err := os.Stat(filepath.Join(p, mod.FileName)); err == nil {
				return fs.SkipDir
			}
		}
		if d.IsDir() || !strings.HasSuffix(p, ".prague") {
			return nil
		}
		text, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var bag diag.Bag
		ast := syntax.Parse(source.NewFile(p, string(text)), &bag)
		for _, im := range ast.Imports {
			out = append(out, strings.Trim(im.Path.Text, `"`))
		}
		return nil
	})
	slices.Sort(out)
	return slices.Compact(out), err
}

// looksRemote is an import string that starts with a host, as a module path
// does, rather than with a file or a local directory.
func looksRemote(im string) bool {
	first, _, ok := strings.Cut(im, "/")
	return ok && strings.Contains(first, ".") && !strings.HasSuffix(first, ".prague")
}

// lockNote says when a resolve rewrote prague.lock, on stderr, in the words
// check and generate use.
func lockNote(stderr io.Writer, f *mod.File, g *mod.Graph) {
	if g.LockWritten {
		fmt.Fprintf(stderr, "praguec: updated %s\n", filepath.Join(f.Dir(), mod.LockName))
	}
}
