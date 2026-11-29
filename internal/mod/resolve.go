package mod

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Module is one required module, resolved and on disk.
type Module struct {
	Path   string
	Ref    string
	Commit string
	// Dir is the module's directory in the cache: where its path's files are.
	Dir string
	// Replace is the local directory a root replace points the module at,
	// "" when it was fetched. Dir is then that directory, Commit is empty,
	// and nothing about it is locked.
	Replace string
	// Used is a module of the workspace, from a root `use` (or the root
	// itself, when it is a module): local like a replace, but a module of the
	// repository rather than a stand-in for a fetched one. Path is empty for
	// a used directory with no prague.mod or no module line, which is then
	// reached by -I alone.
	Used bool
	// Generate is the root prague.mod's generate= for this module: empty
	// when its require says nothing, or the module is required only
	// transitively, and generate then takes the default, used.
	Generate string
}

// Graph is every module a prague.mod requires, directly or through the
// modules it requires, one version of each.
type Graph struct {
	Root    *File
	Modules []*Module
	// LockWritten is whether resolving changed prague.lock.
	LockWritten bool

	// Workspace is whether the root has a `use`. Local holds its used
	// modules, the root's own among them when it is one, pathless ones
	// included.
	Workspace bool
	Local     []*Module
}

// LocalFor is the local module -- used or replaced -- whose directory holds
// the file at abs, the innermost when they nest; nil for none.
func (g *Graph) LocalFor(abs string) *Module {
	if g == nil {
		return nil
	}
	var best *Module
	consider := func(m *Module) {
		if m.Replace == "" {
			return
		}
		rel, err := filepath.Rel(m.Dir, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return
		}
		if best == nil || len(m.Dir) > len(best.Dir) {
			best = m
		}
	}
	for _, m := range g.Modules {
		consider(m)
	}
	for _, m := range g.Local {
		consider(m)
	}
	return best
}

// Options say how much a resolve may do.
type Options struct {
	// Offline forbids the network: every module must be in prague.lock and
	// in the cache.
	Offline bool
	// Update re-resolves every ref, following a tag that moved, instead of
	// building the commit the lock pins.
	Update bool
	// ReadOnly keeps prague.lock as it is, for a resolve of something that is
	// not the working tree -- breaking's baseline. It also ignores every
	// replace: a local checkout is the working tree's, not the baseline's. A
	// `use` still counts, since a used directory is part of the tree.
	ReadOnly bool
	// Replace adds replaces to the root prague.mod's, module path to
	// directory, each overriding the file's for its module: --replace.
	Replace map[string]string
}

// Lookup finds the module an import string is inside: the longest module
// path it starts with, at a segment boundary. rel is the rest of the string,
// the file's path within the module.
func (g *Graph) Lookup(importPath string) (m *Module, rel string, ok bool) {
	if g == nil {
		return nil, "", false
	}
	for _, m := range g.Modules { // longest path first
		if strings.HasPrefix(importPath, m.Path+"/") {
			return m, strings.TrimPrefix(importPath, m.Path+"/"), true
		}
	}
	return nil, "", false
}

// Resolve fetches what root requires, transitively. Two requirements of one
// module are settled the way Go settles them: the newer ref wins, newer
// meaning the higher trailing vX.Y.Z (so prefixed tags like
// schemas/v1.2.0 compare too); two refs that cannot be compared are an
// error, since picking either would be a guess.
func Resolve(root *File, opt Options) (*Graph, error) {
	cache, err := CacheDir()
	if err != nil {
		return nil, err
	}
	lock, err := ReadLock(root.Path)
	if err != nil {
		return nil, err
	}
	r := &resolver{cache: cache, lock: lock, opt: opt, selected: map[string]*Module{}, replace: map[string]string{}}
	g := &Graph{Root: root, Workspace: len(root.Uses) > 0}
	queue := slices.Clone(root.Requires)
	local := func(path, dir string) *Module {
		m := &Module{Path: path, Dir: dir, Replace: dir, Used: true}
		g.Local = append(g.Local, m)
		if path != "" {
			r.selected[path] = m
		}
		return m
	}
	for _, u := range root.Uses {
		dir := root.UseDir(u)
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("%s:%d: use %s: no such directory", root.Path, u.Line, dir)
		}
		sub, err := Read(filepath.Join(dir, FileName))
		switch {
		case err == nil:
			local(sub.Module, dir)
			queue = append(queue, sub.Requires...)
		case os.IsNotExist(err):
			local("", dir)
		default:
			return nil, err
		}
	}
	if g.Workspace && root.Module != "" {
		local(root.Module, root.Dir())
	}
	for _, rp := range root.Replaces {
		if opt.ReadOnly || opt.Replace[rp.Path] != "" {
			continue
		}
		dir := root.ReplaceDir(rp)
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("%s:%d: replace %s => %s: no such directory", root.Path, rp.Line, rp.Path, dir)
		}
		r.replace[rp.Path] = dir
	}
	for path, dir := range opt.Replace {
		if opt.ReadOnly {
			break
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		if st, err := os.Stat(abs); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("--replace %s=%s: no such directory", path, dir)
		}
		r.replace[path] = abs
	}
	for len(queue) > 0 {
		req := queue[0]
		queue = queue[1:]
		if have, ok := r.selected[req.Path]; ok && have.Used {
			continue // the workspace's own module: its files, not a version
		} else if ok {
			if have.Ref == req.Ref {
				continue
			}
			newer, err := newerRef(req.Ref, have.Ref)
			if err != nil {
				return nil, fmt.Errorf("%s is required at %s and at %s: %w", req.Path, have.Ref, req.Ref, err)
			}
			if !newer {
				continue
			}
		}
		m, err := r.materialize(req)
		if err != nil {
			return nil, err
		}
		r.selected[req.Path] = m
		if sub, err := Read(filepath.Join(m.Dir, FileName)); err == nil {
			queue = append(queue, sub.Requires...)
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("%s@%s: %w", m.Path, m.Ref, err)
		}
	}

	for _, req := range root.Requires {
		if m := r.selected[req.Path]; m != nil && !m.Used {
			m.Generate = req.Generate
		}
	}
	for _, m := range r.selected {
		g.Modules = append(g.Modules, m)
	}
	slices.SortFunc(g.Modules, func(a, b *Module) int {
		if d := len(b.Path) - len(a.Path); d != 0 {
			return d
		}
		return strings.Compare(a.Path, b.Path)
	})
	if !opt.ReadOnly {
		for k := range lock.Entries {
			if _, local := r.replace[k.Path]; local {
				continue // kept for when the replace is removed
			}
			if m := r.selected[k.Path]; m != nil && m.Used {
				continue
			}
			if m := r.selected[k.Path]; m == nil || m.Ref != k.Ref {
				delete(lock.Entries, k) // a version nothing selects any more
			}
		}
		if g.LockWritten, err = lock.Write(); err != nil {
			return nil, err
		}
	}
	return g, nil
}

type resolver struct {
	cache    string
	lock     *Lock
	opt      Options
	selected map[string]*Module
	replace  map[string]string
}

// materialize puts one module at one ref on disk and checks it against the
// lock. A locked ref builds the locked commit, and a module whose files do
// not hash to the lock's hash is refused: the lock is the integrity check
// #31 asked for, and a moved tag or an edited cache is an error, never a
// silent change.
func (r *resolver) materialize(req Require) (*Module, error) {
	if dir, ok := r.replace[req.Path]; ok {
		return &Module{Path: req.Path, Ref: req.Ref, Dir: dir, Replace: dir}, nil
	}
	key := LockKey{req.Path, req.Ref}
	entry, locked := r.lock.Entries[key]
	where := req.Path + "@" + req.Ref
	if locked && !r.opt.Update {
		dir := moduleDir(r.cache, req.Path, entry.Commit)
		if _, err := os.Stat(dir); err != nil {
			if r.opt.Offline {
				return nil, fmt.Errorf("%s: locked to %s, which is not in the cache, and --offline forbids fetching it: %w", where, short(entry.Commit), ErrNotCached)
			}
			commit, d, err := fetch(r.cache, req.Path, req.Ref, "")
			if err == nil && commit != entry.Commit {
				commit, d, err = fetch(r.cache, req.Path, req.Ref, entry.Commit)
			}
			if err != nil {
				return nil, err
			}
			if commit != entry.Commit {
				return nil, fmt.Errorf("%s: fetched %s, but prague.lock pins %s", where, short(commit), short(entry.Commit))
			}
			dir = d
		}
		hash, err := hashDir(dir)
		if err != nil {
			return nil, err
		}
		if hash != entry.Hash {
			return nil, fmt.Errorf("%s: the files at %s hash to %s, and prague.lock says %s; the cache was changed, or the lock was edited", where, short(entry.Commit), hash, entry.Hash)
		}
		return &Module{Path: req.Path, Ref: req.Ref, Commit: entry.Commit, Dir: dir}, nil
	}
	if r.opt.Offline {
		return nil, fmt.Errorf("%s: not in prague.lock, and --offline forbids resolving it: %w", where, ErrNotCached)
	}
	commit, dir, err := fetch(r.cache, req.Path, req.Ref, "")
	if err != nil {
		return nil, err
	}
	hash, err := hashDir(dir)
	if err != nil {
		return nil, err
	}
	r.lock.Entries[key] = LockEntry{Commit: commit, Hash: hash}
	return &Module{Path: req.Path, Ref: req.Ref, Commit: commit, Dir: dir}, nil
}

// ErrNotCached is what an offline resolve fails with when a module it needs
// is not in the lock or not in the cache: not a broken schema or a broken
// command, only work that needs the network first. Test with errors.Is.
var ErrNotCached = errors.New("module not available offline")

// Name is what diagnostics call a file of the module: module@ref/file when
// fetched, and the file's own path when replaced by a local directory, so an
// editor can open it.
func (m *Module) Name(rel string) string {
	if m.Replace != "" {
		return filepath.Join(m.Replace, filepath.FromSlash(rel))
	}
	return m.Path + "@" + m.Ref + "/" + rel
}

func short(commit string) string {
	if len(commit) > 12 {
		return commit[:12]
	}
	return commit
}

// reVersion is a ref ending in a semantic version: a prefix ending in `/`,
// or none, then vX[.Y[.Z]][-prerelease][+build].
var reVersion = regexp.MustCompile(`^((?:.*/)?)v(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$`)

// newerRef reports whether ref a is a later version than b. Both must end in
// a semantic version under the same prefix, and are ordered by semver
// precedence: v1.0.0-rc.3 is after v1.0.0-rc.2 and before v1.0.0, and build
// metadata is ignored. A branch, a commit id, or a version under another
// prefix cannot be compared.
func newerRef(a, b string) (bool, error) {
	va, vb := reVersion.FindStringSubmatch(a), reVersion.FindStringSubmatch(b)
	if va == nil || vb == nil || va[1] != vb[1] {
		return false, fmt.Errorf("the two refs are not versions of one tag series, so neither can be picked over the other; require one of them in the root prague.mod")
	}
	for i := 2; i <= 4; i++ {
		x, _ := strconv.Atoi(va[i])
		y, _ := strconv.Atoi(vb[i])
		if x != y {
			return x > y, nil
		}
	}
	return comparePrerelease(va[5], vb[5]) > 0, nil
}

// comparePrerelease orders two prerelease strings by semver precedence; ""
// (a release) is after any prerelease.
func comparePrerelease(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		x, xerr := strconv.ParseUint(pa[i], 10, 64)
		y, yerr := strconv.ParseUint(pb[i], 10, 64)
		var c int
		switch {
		case xerr == nil && yerr == nil:
			c = cmp.Compare(x, y)
		case xerr == nil:
			c = -1 // a numeric identifier is before an alphanumeric one
		case yerr == nil:
			c = 1
		default:
			c = strings.Compare(pa[i], pb[i])
		}
		if c != 0 {
			return c
		}
	}
	return cmp.Compare(len(pa), len(pb))
}
