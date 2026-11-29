package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/load"
	"github.com/praguedb/praguec/internal/mod"
)

// replaceFlag is --replace module=dir, repeatable: a replace for one run,
// over prague.mod's own.
type replaceFlag map[string]string

func (r replaceFlag) String() string { return "" }

func (r replaceFlag) Set(v string) error {
	path, dir, ok := strings.Cut(v, "=")
	if !ok || path == "" || dir == "" {
		return errors.New("--replace is module=dir")
	}
	r[path] = dir
	return nil
}

// modFlags registers --offline and --replace on a command that loads
// schemas. The environment can say offline too, PRAGUE_OFFLINE=1, for a CI
// job that sets it once.
func modFlags(fs *flag.FlagSet) (*bool, replaceFlag) {
	offline := fs.Bool("offline", os.Getenv("PRAGUE_OFFLINE") == "1",
		"never fetch: every required module must be in prague.lock and the cache")
	replace := replaceFlag{}
	fs.Var(replace, "replace", "module=dir: read a required module from a local directory for this run; repeatable")
	return offline, replace
}

// loadSchemas is load.Load through the inputs' prague.mod, when they have
// one: found by walking up from the first input, its requires resolved and
// fetched before anything is parsed. readOnly keeps prague.lock as it is.
func loadSchemas(stderr io.Writer, inputs, roots []string, offline bool, replace replaceFlag, readOnly bool, bag *diag.Bag) (*load.Result, error) {
	graph, err := resolveModules(stderr, inputs, mod.Options{Offline: offline, ReadOnly: readOnly, Replace: replace})
	if err != nil {
		return nil, err
	}
	return load.LoadModules(inputs, roots, graph, bag)
}

// rootMod is the prague.mod an input resolves against: the nearest one above
// it with a `use` -- a workspace root, which holds every file under it --
// else the nearest one at all. "" when there is none.
func rootMod(input string) (string, error) {
	nearest, err := mod.Find(filepath.Dir(input))
	if err != nil || nearest == "" {
		return nearest, err
	}
	for p := nearest; p != ""; {
		f, err := mod.Read(p)
		if err != nil {
			return "", err
		}
		if len(f.Uses) > 0 {
			return p, nil
		}
		parent := filepath.Dir(filepath.Dir(p))
		if parent == filepath.Dir(p) {
			break
		}
		if p, err = mod.Find(parent); err != nil {
			return "", err
		}
	}
	return nearest, nil
}

func resolveModules(stderr io.Writer, inputs []string, opt mod.Options) (*mod.Graph, error) {
	// One run is one graph: every input that has a prague.mod above it must
	// resolve against the same root -- one workspace, or one module outside
	// any -- or its imports would resolve against another's requires.
	path := ""
	for _, in := range inputs {
		p, err := rootMod(in)
		if err != nil {
			return nil, err
		}
		if p == "" || p == path {
			continue
		}
		if path != "" {
			return nil, fmt.Errorf("the inputs belong to two modules, %s and %s, and no workspace holds both; run each module separately, or `use` both from one root prague.mod", path, p)
		}
		path = p
	}
	if path == "" {
		return nil, nil
	}
	f, err := mod.Read(path)
	if err != nil {
		return nil, err
	}
	if len(f.Requires) == 0 && len(f.Uses) == 0 && len(opt.Replace) == 0 {
		return nil, nil
	}
	g, err := mod.Resolve(f, opt)
	if err != nil {
		return nil, err
	}
	if g.LockWritten {
		fmt.Fprintf(stderr, "praguec: updated %s\n", filepath.Join(f.Dir(), mod.LockName))
	}
	return g, nil
}

// loadFailed reports a load that never reached the schemas, and picks its
// exit: exitNotCached for an offline resolve missing a module, exitUsage for
// everything else.
func loadFailed(stderr io.Writer, prefix string, err error) int {
	fmt.Fprintln(stderr, prefix, err)
	if errors.Is(err, mod.ErrNotCached) {
		return exitNotCached
	}
	return exitUsage
}
