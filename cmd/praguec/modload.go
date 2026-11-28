package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/praguedb/praguec/internal/diag"
	"github.com/praguedb/praguec/internal/load"
	"github.com/praguedb/praguec/internal/mod"
)

// offlineFlag registers --offline on a command that loads schemas. The
// environment can say the same, PRAGUE_OFFLINE=1, for a CI job that sets it
// once.
func offlineFlag(fs *flag.FlagSet) *bool {
	return fs.Bool("offline", os.Getenv("PRAGUE_OFFLINE") == "1",
		"never fetch: every required module must be in prague.lock and the cache")
}

// loadSchemas is load.Load through the inputs' prague.mod, when they have
// one: found by walking up from the first input, its requires resolved and
// fetched before anything is parsed. readOnly keeps prague.lock as it is.
func loadSchemas(stderr io.Writer, inputs, roots []string, offline, readOnly bool, bag *diag.Bag) (*load.Result, error) {
	graph, err := resolveModules(stderr, inputs, mod.Options{Offline: offline, ReadOnly: readOnly})
	if err != nil {
		return nil, err
	}
	return load.LoadModules(inputs, roots, graph, bag)
}

func resolveModules(stderr io.Writer, inputs []string, opt mod.Options) (*mod.Graph, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	path, err := mod.Find(filepath.Dir(inputs[0]))
	if err != nil || path == "" {
		return nil, err
	}
	f, err := mod.Read(path)
	if err != nil {
		return nil, err
	}
	if len(f.Requires) == 0 {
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
