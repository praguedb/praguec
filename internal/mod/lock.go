package mod

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// LockName is the file beside prague.mod that pins every resolved module.
// It is a lock rather than a sum because a require names a ref, and a tag
// can move: the lock records the commit the ref meant and a hash of what
// was fetched, so a build never follows a moved tag in silence.
const LockName = "prague.lock"

const lockHeader = "# prague.lock: the commit and content each required module resolved to. Commit this file."

// Lock is prague.lock: one entry per module and ref.
type Lock struct {
	Path    string
	Entries map[LockKey]LockEntry
}

// LockKey is a module at a ref.
type LockKey struct{ Path, Ref string }

// LockEntry is what a ref resolved to.
type LockEntry struct {
	Commit string
	// Hash is "sha256:<hex>" over the module's files; see hashDir.
	Hash string
}

// ReadLock reads the lock beside a prague.mod, empty when there is none.
func ReadLock(modPath string) (*Lock, error) {
	l := &Lock{Path: filepath.Join(filepath.Dir(modPath), LockName), Entries: map[LockKey]LockEntry{}}
	text, err := os.ReadFile(l.Path)
	if os.IsNotExist(err) {
		return l, nil
	}
	if err != nil {
		return nil, err
	}
	sc := bufio.NewScanner(bytes.NewReader(text))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 4 || !strings.HasPrefix(f[3], "sha256:") {
			return nil, fmt.Errorf("%s:%d: a lock line is `<module> <ref> <commit> sha256:<hash>`", l.Path, n)
		}
		l.Entries[LockKey{f[0], f[1]}] = LockEntry{Commit: f[2], Hash: f[3]}
	}
	return l, sc.Err()
}

// Format renders the lock, sorted, so that it diffs cleanly.
func (l *Lock) Format() []byte {
	keys := make([]LockKey, 0, len(l.Entries))
	for k := range l.Entries {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b LockKey) int {
		if c := strings.Compare(a.Path, b.Path); c != 0 {
			return c
		}
		return strings.Compare(a.Ref, b.Ref)
	})
	var b bytes.Buffer
	b.WriteString(lockHeader + "\n")
	for _, k := range keys {
		e := l.Entries[k]
		fmt.Fprintf(&b, "%s %s %s %s\n", k.Path, k.Ref, e.Commit, e.Hash)
	}
	return b.Bytes()
}

// Write saves the lock when its text changed, and reports whether it did.
func (l *Lock) Write() (bool, error) {
	text := l.Format()
	if old, err := os.ReadFile(l.Path); err == nil && bytes.Equal(old, text) {
		return false, nil
	}
	return true, writeAtomic(l.Path, text)
}

// writeAtomic writes text to path through a temporary file beside it and a
// rename, so a concurrent praguec reading the lock sees the old text or the
// new one, never a torn write.
func writeAtomic(path string, text []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.Write(text); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
