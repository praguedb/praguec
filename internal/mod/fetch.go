package mod

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// knownHosts are the hosts whose repositories are host/owner/repo, so a
// module path there needs no marker for where the repository ends.
var knownHosts = map[string]bool{"github.com": true, "gitlab.com": true, "bitbucket.org": true}

// Repo splits a module path into the repository to fetch and the directory
// inside it: github.com/org/repo/schemas is https://github.com/org/repo.git
// and schemas. Elsewhere the segment ending in .git ends the repository,
// git.example.com/team/schemas.git/currency. The URL is https; git's own
// url.<base>.insteadOf rewrites it to ssh, a mirror or a local path, which is
// also how a test points a module at a repository on disk.
func Repo(path string) (url, subdir string, err error) {
	segs := strings.Split(path, "/")
	end := -1
	if knownHosts[segs[0]] {
		if len(segs) < 3 {
			return "", "", fmt.Errorf("%s: a module on %s is at least %s/<owner>/<repo>", path, segs[0], segs[0])
		}
		end = 3
	} else {
		for i, s := range segs {
			if i > 0 && strings.HasSuffix(s, ".git") {
				end = i + 1
				break
			}
		}
		if end < 0 {
			return "", "", fmt.Errorf("%s: say where the repository ends with a .git segment, as in %s/<repo>.git/<dir>", path, segs[0])
		}
	}
	repo := strings.TrimSuffix(strings.Join(segs[:end], "/"), ".git")
	return "https://" + repo + ".git", strings.Join(segs[end:], "/"), nil
}

// CacheDir is where fetched modules live: $PRAGUE_MODCACHE, or praguec/mod
// under the user's cache directory.
func CacheDir() (string, error) {
	if d := os.Getenv("PRAGUE_MODCACHE"); d != "" {
		return filepath.Abs(d)
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("no cache directory (%v); set PRAGUE_MODCACHE", err)
	}
	return filepath.Join(base, "praguec", "mod"), nil
}

// moduleDir is where one module at one commit is extracted. Keyed by commit,
// not ref: a ref is a name for a commit, and two refs naming one commit are
// one tree.
func moduleDir(cache, path, commit string) string {
	return filepath.Join(cache, filepath.FromSlash(path)+"@"+commit)
}

var reCommit = regexp.MustCompile(`^[0-9a-f]{40}$`)

// fetch brings ref of the module at path into the cache and returns the
// commit it resolved to. A version is the tag <dir>/vX.Y.Z (vX.Y.Z for the
// repository's root), a pseudo-version the commit it names, and anything
// else a git ref, a full commit id fetched as one. The objects go into one
// bare repository per URL, fetched at depth 1 where the target is a name,
// and only the module's schema files are extracted from it, with the
// repository's prague.mod beside them -- which must publish the module.
func fetch(cache, path, ref, want string) (commit, dir string, err error) {
	url, subdir, err := Repo(path)
	if err != nil {
		return "", "", err
	}
	bare, err := bareRepo(cache, url)
	if err != nil {
		return "", "", err
	}
	target, pseudo, err := gitTarget(path, ref)
	if err != nil {
		return "", "", err
	}
	switch {
	case want != "":
		// The lock's commit, when the ref no longer names it -- or a
		// pseudo-version, whose commit only the lock spells in full.
		if _, err := git(bare, "fetch", "-q", "--depth", "1", url, want); err != nil {
			return "", "", fmt.Errorf("%s: %s is locked to %s, which %s does not serve: %w", path, ref, want, url, err)
		}
		commit = want
	case pseudo:
		if commit, err = fetchCommit(bare, url, target); err != nil {
			return "", "", fmt.Errorf("%s@%s: %w", path, ref, err)
		}
	default:
		if _, err := git(bare, "fetch", "-q", "--depth", "1", url, target); err != nil {
			// Only a fetch that reached the repository and found no such
			// ref is a missing version; anything else -- the network, the
			// credentials, the host -- is the fetch's own failure.
			if IsVersion(ref) && strings.Contains(err.Error(), "couldn't find remote ref") {
				prefix, _ := TagPrefix(path)
				return "", "", fmt.Errorf("%s: no version %s: %s has no tag %s%s", path, ref, url, prefix, ref)
			}
			return "", "", fmt.Errorf("%s@%s: cannot fetch %s: %w", path, ref, url, err)
		}
		out, err := git(bare, "rev-parse", "FETCH_HEAD^{commit}")
		if err != nil {
			return "", "", err
		}
		commit = strings.TrimSpace(out)
	}
	dir = moduleDir(cache, path, commit)
	if _, err := os.Stat(dir); err == nil {
		return commit, dir, nil
	}
	modText, err := gitBytes(bare, "show", commit+":"+FileName)
	if err != nil {
		return "", "", fmt.Errorf("%s@%s: the repository has no %s at its root at %s, so it publishes no module", path, ref, FileName, short(commit))
	}
	if err := checkPublishes(path, ref, commit, subdir, modText); err != nil {
		return "", "", err
	}
	args := []string{"archive", "--format=tar", commit}
	if subdir != "" {
		args = append(args, "--", subdir)
	}
	tarball, err := gitBytes(bare, args...)
	if err != nil {
		return "", "", fmt.Errorf("%s: %s has no directory %q: %w", path, ref, subdir, err)
	}
	tmp, err := os.MkdirTemp(filepath.Dir(bare), "extract-")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(tmp)
	if err := Untar(bytes.NewReader(tarball), tmp, subdir); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(filepath.Join(tmp, FileName), modText, 0o644); err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return "", "", err
	}
	if err := os.Rename(tmp, dir); err != nil && !errors.Is(err, fs.ErrExist) {
		if _, statErr := os.Stat(dir); statErr != nil { // a concurrent fetch may have won
			return "", "", err
		}
	}
	return commit, dir, nil
}

// bareRepo is the cache's bare repository for url, made on first use.
func bareRepo(cache, url string) (string, error) {
	sum := sha256.Sum256([]byte(url))
	bare := filepath.Join(cache, "git", hex.EncodeToString(sum[:8]))
	if _, err := os.Stat(filepath.Join(bare, "HEAD")); err != nil {
		if err := os.MkdirAll(bare, 0o755); err != nil {
			return "", err
		}
		if _, err := git(bare, "init", "--bare", "-q"); err != nil {
			return "", err
		}
	}
	return bare, nil
}

// checkPublishes is Go's module-line check, for a repository that publishes
// folders: at the commit, the root prague.mod must name the repository and
// publish the module's folder, or the version is not one of this module.
func checkPublishes(path, ref, commit, subdir string, text []byte) error {
	f, err := Parse(FileName, text)
	if err != nil {
		return fmt.Errorf("%s@%s: the repository's %s at %s: %w", path, ref, FileName, short(commit), err)
	}
	repo := strings.TrimSuffix(strings.TrimSuffix(path, subdir), "/")
	folder := subdir
	if folder == "" {
		folder = "."
	}
	if f.Module != repo || !f.PublishesDir(subdir) {
		return fmt.Errorf("%s@%s: the repository's %s at %s does not publish this module; it needs `module %s` and `publish %s`", path, ref, FileName, short(commit), repo, folder)
	}
	return nil
}

// fetchCommit fetches the repository's branches and tags in full and finds
// the commit an abbreviated id names: what a pseudo-version holds.
func fetchCommit(bare, url, prefix string) (string, error) {
	if err := fetchAll(bare, url); err != nil {
		return "", err
	}
	out, err := git(bare, "rev-parse", "--verify", "-q", prefix+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("%s has no commit %s", url, prefix)
	}
	return strings.TrimSpace(out), nil
}

// fetchAll fetches every branch and tag of url, with history, into bare.
func fetchAll(bare, url string) error {
	args := []string{"fetch", "-q", "--force", "--tags"}
	if _, err := os.Stat(filepath.Join(bare, "shallow")); err == nil {
		args = append(args, "--unshallow")
	}
	args = append(args, url, "+refs/heads/*:refs/prague/heads/*")
	if _, err := git(bare, args...); err != nil {
		return fmt.Errorf("fetching %s: %w", url, err)
	}
	return nil
}

func git(dir string, args ...string) (string, error) {
	b, err := gitBytes(dir, args...)
	return string(b), err
}

func gitBytes(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("git %s: %s", args[0], msg)
		}
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out, nil
}

// Untar writes a tar stream's schema files under dir, dropping the strip
// prefix from each name, and refuses an entry that would land outside dir.
// Only *.prague files are written: a module is its schemas.
func Untar(r io.Reader, dir, strip string) error {
	tr := tar.NewReader(r)
	prefix := ""
	if strip != "" {
		prefix = strings.TrimSuffix(strip, "/") + "/"
	}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || !strings.HasSuffix(h.Name, ".prague") {
			continue
		}
		name := h.Name
		if prefix != "" {
			if !strings.HasPrefix(name, prefix) {
				continue
			}
			name = strings.TrimPrefix(name, prefix)
		}
		p := filepath.Join(dir, filepath.FromSlash(name))
		if rel, err := filepath.Rel(dir, p); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("archive entry %q escapes %s", h.Name, dir)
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

// hashDir is the module's content hash: sha256 over each file's
// slash-separated path and sha256, sorted by path. It names the tree, so a
// tag moved to a commit with the same files hashes the same, and a cache
// edited by hand does not.
func hashDir(dir string) (string, error) {
	var lines []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		sum := sha256.Sum256(b)
		lines = append(lines, filepath.ToSlash(rel)+"\x00"+hex.EncodeToString(sum[:])+"\n")
		return nil
	})
	if err != nil {
		return "", err
	}
	slices.Sort(lines)
	h := sha256.New()
	for _, l := range lines {
		io.WriteString(h, l)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}
