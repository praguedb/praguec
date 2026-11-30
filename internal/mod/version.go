package mod

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Versions follow Go's modules: module github.com/org/repo/<dir> has version
// vX.Y.Z at the git tag <dir>/vX.Y.Z, and a module at the repository root at
// the plain tag vX.Y.Z. A require names the version, and praguec finds the
// tag. A commit no tag names is a pseudo-version, vX.Y.Z-0.<time>-<hex> or
// v0.0.0-<time>-<hex>, which sorts before the release it leads to, so MVS
// orders it with the rest. There is no /vN path suffix: a schema graph has
// one version of a module, and a new major replaces the old one under MVS.

// reSemver is a semantic version as a require writes it.
var reSemver = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$`)

// rePseudo is a pseudo-version's tail: <yyyymmddhhmmss>-<12 hex>.
var rePseudo = regexp.MustCompile(`(?:^|[.-])(\d{14})-([0-9a-f]{12})$`)

// IsVersion is whether ref is a semantic version, pseudo-versions included,
// rather than a git ref.
func IsVersion(ref string) bool { return reSemver.MatchString(ref) }

// pseudoCommit is the commit prefix a pseudo-version names, "" if ref is not
// one.
func pseudoCommit(ref string) string {
	if !IsVersion(ref) {
		return ""
	}
	pre := reSemver.FindStringSubmatch(ref)[4]
	if m := rePseudo.FindStringSubmatch(pre); m != nil {
		return m[2]
	}
	return ""
}

// TagPrefix is what a module's version tags start with: its directory in the
// repository and a slash, or nothing at the root.
func TagPrefix(path string) (string, error) {
	_, subdir, err := Repo(path)
	if err != nil {
		return "", err
	}
	if subdir == "" {
		return "", nil
	}
	return subdir + "/", nil
}

// gitTarget is what to fetch for a require's ref: the version's tag, a
// pseudo-version's commit prefix (which only the lock can turn into a full
// id), or the ref as written -- a branch, a commit id, or a full tag name
// from before versions, kept as an alias.
func gitTarget(path, ref string) (target string, pseudo bool, err error) {
	if c := pseudoCommit(ref); c != "" {
		return c, true, nil
	}
	if IsVersion(ref) {
		prefix, err := TagPrefix(path)
		if err != nil {
			return "", false, err
		}
		return "refs/tags/" + prefix + ref, false, nil
	}
	return ref, false, nil
}

// CompareVersions orders two semantic versions by semver precedence.
func CompareVersions(a, b string) int {
	va, vb := reSemver.FindStringSubmatch(a), reSemver.FindStringSubmatch(b)
	for i := 1; i <= 3; i++ {
		x, _ := strconv.ParseUint(va[i], 10, 64)
		y, _ := strconv.ParseUint(vb[i], 10, 64)
		if x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	return comparePrerelease(va[4], vb[4])
}

// Versions lists the module's released versions, tags under its prefix, by
// semver precedence, oldest first.
func Versions(path string) ([]string, error) {
	url, _, err := Repo(path)
	if err != nil {
		return nil, err
	}
	prefix, _ := TagPrefix(path)
	out, err := git("", "ls-remote", "--tags", "--refs", url, "refs/tags/"+prefix+"v*")
	if err != nil {
		return nil, fmt.Errorf("%s: listing tags of %s: %w", path, url, err)
	}
	var vs []string
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		v := strings.TrimPrefix(f[1], "refs/tags/"+prefix)
		if IsVersion(v) && pseudoCommit(v) == "" && !strings.Contains(v, "/") {
			vs = append(vs, v)
		}
	}
	slices.SortFunc(vs, CompareVersions)
	return slices.Compact(vs), nil
}

// Latest is the newest release among versions, a stable one over any
// prerelease unless there is none.
func Latest(versions []string) string {
	for i := len(versions) - 1; i >= 0; i-- {
		if reSemver.FindStringSubmatch(versions[i])[4] == "" {
			return versions[i]
		}
	}
	if len(versions) > 0 {
		return versions[len(versions)-1]
	}
	return ""
}

// pseudoVersion names commit by Go's rule: after the newest version tag
// base that is an ancestor of it, vX.Y.(Z+1)-0.<time>-<hex> for a release
// and vX.Y.Z-pre.0.<time>-<hex> for a prerelease; with none, v0.0.0-<time>-<hex>.
func pseudoVersion(base string, when time.Time, commit string) string {
	stamp := when.UTC().Format("20060102150405") + "-" + commit[:12]
	if base == "" {
		return "v0.0.0-" + stamp
	}
	m := reSemver.FindStringSubmatch(base)
	if m[4] != "" {
		return "v" + m[1] + "." + m[2] + "." + m[3] + "-" + m[4] + ".0." + stamp
	}
	patch, _ := strconv.ParseUint(m[3], 10, 64)
	return fmt.Sprintf("v%s.%s.%d-0.%s", m[1], m[2], patch+1, stamp)
}

// Query turns what `praguec mod require <module>@<query>` names into the
// version prague.mod records: latest is the newest release, a version is
// itself, and a branch or commit id is the pseudo-version of the commit it
// names now -- or the version, when a version tag is on that commit.
func Query(path, query string) (string, error) {
	if query == "latest" {
		vs, err := Versions(path)
		if err != nil {
			return "", err
		}
		if len(vs) == 0 {
			prefix, _ := TagPrefix(path)
			return "", fmt.Errorf("%s has no versions: no tag %sv<semver>", path, prefix)
		}
		return Latest(vs), nil
	}
	if IsVersion(query) {
		return query, nil
	}
	url, _, err := Repo(path)
	if err != nil {
		return "", err
	}
	cache, err := CacheDir()
	if err != nil {
		return "", err
	}
	bare, unlock, err := openRepo(cache, url)
	if err != nil {
		return "", err
	}
	defer unlock()
	if err := fetchAll(bare, url); err != nil {
		return "", err
	}
	commit := ""
	for _, rev := range []string{"refs/prague/heads/" + query, "refs/tags/" + query, query} {
		if out, err := git(bare, "rev-parse", "--verify", "-q", rev+"^{commit}"); err == nil {
			commit = strings.TrimSpace(out)
			break
		}
	}
	if commit == "" {
		return "", fmt.Errorf("%s: %s names no branch, tag or commit of %s", path, query, url)
	}
	prefix, _ := TagPrefix(path)
	base := ""
	if out, err := git(bare, "describe", "--tags", "--abbrev=0", "--match", prefix+"v[0-9]*", commit); err == nil {
		tag := strings.TrimSpace(out)
		if v := strings.TrimPrefix(tag, prefix); IsVersion(v) && pseudoCommit(v) == "" {
			at, _ := git(bare, "rev-parse", "refs/tags/"+tag+"^{commit}")
			if strings.TrimSpace(at) == commit {
				return v, nil
			}
			base = v
		}
	}
	out, err := git(bare, "show", "-s", "--format=%ct", commit)
	if err != nil {
		return "", err
	}
	var secs int64
	if _, err := fmt.Sscan(strings.TrimSpace(out), &secs); err != nil {
		return "", errors.New("unreadable commit time")
	}
	return pseudoVersion(base, time.Unix(secs, 0), commit), nil
}
