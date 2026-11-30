package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// releasePlan is one published folder's release: its tag, the bump that
// chose it, and the files that decided the bump.
type releasePlan struct {
	Dir     string `json:"dir"`
	Module  string `json:"module"`
	Tag     string `json:"tag"`
	Version string `json:"version"`
	// Bump is first, patch, minor or major.
	Bump string `json:"bump"`
	// Last is the stable tag the release is measured against, "" for a
	// first release.
	Last string `json:"last"`
	// New are the schema files the baseline did not have; Declarations the
	// ones whose declarations changed; Doc the ones whose doc comments
	// alone did; Other the ones whose comments or layout alone did.
	New          []string `json:"new"`
	Declarations []string `json:"declarations"`
	Doc          []string `json:"doc"`
	Other        []string `json:"other"`
	// Affected are the files that import a changed one and are unchanged
	// themselves.
	Affected []string     `json:"affected"`
	Breaks   []breakEntry `json:"breaks"`
	// Message is the tag's annotation: the tag, then the report.
	Message string `json:"message"`
}

type releaseSkip struct {
	Dir    string `json:"dir"`
	Module string `json:"module"`
	Reason string `json:"reason"`
}

type releaseReport struct {
	Version  int           `json:"version"`
	Released bool          `json:"released"`
	Releases []releasePlan `json:"releases"`
	Skipped  []releaseSkip `json:"skipped"`
	// summary is the markdown report, skipped folders included.
	summary []string
}

const releaseUsage = `praguec mod release plans the release of each folder the repository publishes.

Usage:
        praguec mod release [flags]

Each folder in prague.mod's publish lines is checked, then measured against its last stable
tag, <dir>/vX.Y.Z (vX.Y.Z for publish .):
        nothing changed and nothing affected     no release (with --force, a patch)
        new files, doc comments, formatting      patch
        an existing file's declarations changed  minor
        a break at --level                       major
A folder with no stable tag is released at --first. Nothing is pushed; --tag creates the
annotated tags locally.

Flags:
        --only dirs        comma- or space-separated published folders; the rest are skipped
        --since ref        measure against ref instead of the last stable tag
        --level l          what a major is: source (the default) or wire
        --first v          the first release's version (default 1.0.0)
        --prerelease       <version>-rc.N, continuing that version's highest rc
        --force            release a patch even where nothing changed
        --format f         markdown (the default), json, or github: markdown on stdout and
                           each break as a GitHub annotation on stderr
        --tag              create the annotated tags
`

func modRelease(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("praguec mod release", flag.ContinueOnError)
	fl.SetOutput(stderr)
	fl.Usage = func() { fmt.Fprint(stderr, releaseUsage) }
	onlyFlag := fl.String("only", "", "published folders to consider")
	since := fl.String("since", "", "baseline revision")
	levelFlag := fl.String("level", "source", "source or wire")
	first := fl.String("first", "1.0.0", "the first release's version")
	prerelease := fl.Bool("prerelease", false, "release a -rc.N")
	force := fl.Bool("force", false, "release a patch where nothing changed")
	format := fl.String("format", "markdown", "markdown, json or github")
	tag := fl.Bool("tag", false, "create the annotated tags")
	if err := fl.Parse(args); err != nil {
		return parseFailed(err)
	}
	if fl.NArg() > 0 {
		return exitUsage
	}
	if *levelFlag != "source" && *levelFlag != "wire" {
		fmt.Fprintf(stderr, "praguec mod release: unknown --level %q; it is source or wire\n", *levelFlag)
		return exitUsage
	}
	if *format != "markdown" && *format != "json" && *format != "github" {
		fmt.Fprintf(stderr, "praguec mod release: unknown --format %q; it is markdown, json or github\n", *format)
		return exitUsage
	}
	if !semver.MatchString(*first) {
		fmt.Fprintf(stderr, "praguec mod release: --first %q is not X.Y.Z\n", *first)
		return exitUsage
	}
	f, err := rootFile()
	if err != nil {
		fmt.Fprintln(stderr, "praguec mod release:", err)
		return exitUsage
	}
	if len(f.Publishes) == 0 {
		fmt.Fprintf(stderr, "praguec mod release: %s publishes nothing; add a publish <dir> line\n", f.Path)
		return exitUsage
	}
	// Every path below is the repository root's, as prague.mod names them.
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "praguec mod release:", err)
		return exitUsage
	}
	if err := os.Chdir(f.Dir()); err != nil {
		fmt.Fprintln(stderr, "praguec mod release:", err)
		return exitUsage
	}
	defer os.Chdir(wd)

	only := strings.FieldsFunc(*onlyFlag, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' || r == '\n' })
	for _, o := range only {
		if !f.PublishesDir(o) {
			fmt.Fprintf(stderr, "praguec mod release: --only names %q, which prague.mod does not publish\n", o)
			return exitUsage
		}
	}
	opt := releaseOptions{since: *since, level: *levelFlag, first: *first, prerelease: *prerelease, force: *force, annotate: *format == "github"}
	r := &releaseReport{Version: 1, Releases: []releasePlan{}, Skipped: []releaseSkip{}}
	for _, p := range f.Publishes {
		module := f.PublishedPath(p)
		if len(only) > 0 && !slices.Contains(only, p.Dir) {
			r.Skipped = append(r.Skipped, releaseSkip{p.Dir, module, "not in --only"})
			r.summary = append(r.summary, fmt.Sprintf("### %s: not in `--only`, skipped", p.Dir))
			continue
		}
		prefix := p.Dir + "/"
		if p.Dir == "." {
			prefix = ""
		}
		plan, code := planRelease(r, p.Dir, module, prefix, opt, stderr)
		if code != exitOK {
			return code
		}
		if plan != nil {
			r.Releases = append(r.Releases, *plan)
		}
	}
	r.Released = len(r.Releases) > 0

	if *tag {
		for _, p := range r.Releases {
			if _, err := gitOut("tag", "-a", p.Tag, "-m", p.Message); err != nil {
				fmt.Fprintf(stderr, "praguec mod release: tagging %s: %v\n", p.Tag, err)
				return exitUsage
			}
		}
	}
	if *format == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.Encode(r)
		return exitOK
	}
	fmt.Fprintln(stdout, strings.Join(r.summary, "\n"))
	return exitOK
}

type releaseOptions struct {
	since, level, first string
	prerelease, force   bool
	annotate            bool
}

var semver = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)

// planRelease is one folder's release, nil when there is none; its report
// lines go to r.summary, and a skip to r.Skipped.
func planRelease(r *releaseReport, dir, module, prefix string, opt releaseOptions, stderr io.Writer) (*releasePlan, int) {
	// A tag of a schema that does not check breaks every consumer's build.
	if _, errs, code := sub("check", dir); code != exitOK {
		fmt.Fprint(stderr, errs)
		fmt.Fprintf(stderr, "praguec mod release: %s does not check; nothing is tagged\n", dir)
		return nil, exitDiags
	}
	tagList, err := gitOut("tag", "--list", prefix+"v*")
	if err != nil {
		fmt.Fprintln(stderr, "praguec mod release:", err)
		return nil, exitUsage
	}
	tags := strings.Fields(tagList)
	stable := stableVersions(tags, prefix)

	p := &releasePlan{Dir: dir, Module: module, New: []string{}, Declarations: []string{}, Doc: []string{}, Other: []string{}, Affected: []string{}, Breaks: []breakEntry{}}
	var heading string
	if len(stable) == 0 {
		p.Bump, p.Version = "first", opt.first
		heading = fmt.Sprintf("### %s: first release", dir)
	} else {
		last := stable[len(stable)-1]
		p.Last = prefix + "v" + last.String()
		base := p.Last
		if opt.since != "" {
			base = opt.since
		}
		c, code := classify(dir, base, opt.level, stderr)
		if code != exitOK {
			return nil, code
		}
		p.New, p.Declarations, p.Doc, p.Other, p.Breaks = c.new, c.declarations, c.doc, c.other, c.breaks
		p.Bump = c.bump()
		if p.Bump == "" {
			if !opt.force {
				reason := fmt.Sprintf("nothing in `%s` changed since `%s`", dir, base)
				r.Skipped = append(r.Skipped, releaseSkip{dir, module, strings.ReplaceAll(reason, "`", "")})
				r.summary = append(r.summary, fmt.Sprintf("### %s: %s, nothing to tag", dir, reason))
				return nil, exitOK
			}
			p.Bump = "patch"
		}
		for _, a := range c.affected {
			if !slices.Contains(c.changed, a) {
				p.Affected = append(p.Affected, a)
			}
		}
		p.Version = last.bump(p.Bump).String()
		heading = fmt.Sprintf("### %s: %s, since `%s`", dir, p.Bump, base)
		if opt.annotate {
			// The JSON report already chose the bump; these are for the diff.
			_, errs, _ := sub("breaking", "--against", base, "--level", opt.level, "--error-format", "github-actions", dir)
			fmt.Fprint(stderr, errs)
		}
	}
	if opt.prerelease {
		p.Version += "-rc." + strconv.Itoa(nextRC(tags, prefix+"v"+p.Version))
	}
	p.Tag = prefix + "v" + p.Version

	lines := []string{fmt.Sprintf("Version: `%s`", p.Tag)}
	section := func(title string, paths []string) {
		if len(paths) > 0 {
			lines = append(lines, title+":")
			for _, f := range paths {
				lines = append(lines, "- `"+f+"`")
			}
		}
	}
	section("New schemas", p.New)
	section("Declarations changed", p.Declarations)
	section("Doc comments only", p.Doc)
	section("Comments or formatting only", p.Other)
	section("Affected (imports a changed schema)", p.Affected)
	if len(p.Breaks) > 0 {
		lines = append(lines, fmt.Sprintf("Breaking (%s level):", opt.level))
		for _, b := range p.Breaks {
			lines = append(lines, fmt.Sprintf("- %s `%s:%d`: %s", b.Code, b.File, b.Line, b.Message))
		}
	}
	p.Message = p.Tag + "\n\n" + strings.Join(lines, "\n") + "\n"
	r.summary = append(r.summary, heading)
	r.summary = append(r.summary, lines...)
	return p, exitOK
}

// changes is what changed in one folder since its baseline, sorted into the
// classes the bump reads.
type changes struct {
	affected, changed             []string
	new, declarations, doc, other []string
	breaks                        []breakEntry
}

// bump is the release the changes call for: major for a break, minor for a
// changed declaration, patch for anything else that changed, "" for nothing.
// A new file alone is a patch: breaking counts its declarations as schema
// changes, and nothing that existed changed.
func (c *changes) bump() string {
	switch {
	case len(c.breaks) > 0:
		return "major"
	case len(c.declarations) > 0:
		return "minor"
	case len(c.affected) > 0 || len(c.changed) > 0:
		return "patch"
	}
	return ""
}

// classify measures dir against base: affected, git's changed files, and the
// full source-level breaking report, filtered to level. A file with a break
// changed its declarations, even where --level wire drops the break.
func classify(dir, base, level string, stderr io.Writer) (*changes, int) {
	c := &changes{}
	out, errs, code := sub("affected", "--since", base, dir)
	if code != exitOK {
		fmt.Fprint(stderr, errs)
		return nil, code
	}
	// Every path is written with /, as git writes it, on every platform.
	for _, f := range strings.Fields(out) {
		c.affected = append(c.affected, filepath.ToSlash(f))
	}
	pathspec := dir + "/*.prague"
	if dir == "." {
		pathspec = "*.prague"
	}
	diff, err := gitOut("diff", "--relative", "--name-only", base, "--", pathspec)
	if err != nil {
		fmt.Fprintln(stderr, "praguec mod release:", err)
		return nil, exitUsage
	}
	untracked, err := gitOut("ls-files", "--others", "--exclude-standard", "--", pathspec)
	if err != nil {
		fmt.Fprintln(stderr, "praguec mod release:", err)
		return nil, exitUsage
	}
	c.changed = sortedSet(append(strings.Fields(diff), strings.Fields(untracked)...))

	out, errs, code = sub("breaking", "--against", base, "--level", "source", "--format", "json", dir)
	if code != exitOK && code != exitDiags {
		fmt.Fprint(stderr, errs)
		return nil, code
	}
	var rep breakingReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		fmt.Fprint(stderr, errs)
		fmt.Fprintln(stderr, "praguec mod release: breaking's report:", err)
		return nil, exitUsage
	}
	// A file holding a break changed its declarations, whether or not
	// level counts the break; one reported against the baseline names the
	// file as it was there, "<file>@<base>".
	var broken []string
	for _, b := range rep.Breaks {
		b.File = filepath.ToSlash(b.File)
		if level == "source" || b.Level == "wire" {
			c.breaks = append(c.breaks, b)
		}
		broken = append(broken, strings.TrimSuffix(b.File, "@"+base))
	}
	for _, f := range c.changed {
		if _, err := gitOut("cat-file", "-e", base+":./"+f); err != nil {
			c.new = append(c.new, f)
		}
	}
	notNew := func(f string) bool { return !slices.Contains(c.new, f) }
	var decl, doc []string
	for _, ch := range rep.Changes {
		switch ch.Level {
		case "schema":
			decl = append(decl, filepath.ToSlash(ch.File))
		case "doc":
			doc = append(doc, filepath.ToSlash(ch.File))
		}
	}
	c.declarations = sortedSet(slices.DeleteFunc(append(decl, broken...), func(f string) bool { return !notNew(f) }))
	c.doc = sortedSet(slices.DeleteFunc(doc, func(f string) bool { return !notNew(f) || slices.Contains(c.declarations, f) }))
	for _, f := range c.changed {
		if notNew(f) && !slices.Contains(c.declarations, f) && !slices.Contains(c.doc, f) {
			c.other = append(c.other, f)
		}
	}
	return c, exitOK
}

type semVersion struct{ major, minor, patch int }

func (v semVersion) String() string { return fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.patch) }

func (v semVersion) bump(kind string) semVersion {
	switch kind {
	case "major":
		return semVersion{v.major + 1, 0, 0}
	case "minor":
		return semVersion{v.major, v.minor + 1, 0}
	}
	return semVersion{v.major, v.minor, v.patch + 1}
}

// stableVersions is every <prefix>vX.Y.Z in tags, rcs and the rest left out,
// oldest first.
func stableVersions(tags []string, prefix string) []semVersion {
	var out []semVersion
	for _, t := range tags {
		rest, ok := strings.CutPrefix(t, prefix+"v")
		if m := semver.FindStringSubmatch(rest); ok && m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			c, _ := strconv.Atoi(m[3])
			out = append(out, semVersion{a, b, c})
		}
	}
	slices.SortFunc(out, func(x, y semVersion) int {
		if x.major != y.major {
			return x.major - y.major
		}
		if x.minor != y.minor {
			return x.minor - y.minor
		}
		return x.patch - y.patch
	})
	return out
}

// nextRC is one past the highest <tag>-rc.N in tags, 1 for none.
func nextRC(tags []string, tag string) int {
	n := 0
	for _, t := range tags {
		if rest, ok := strings.CutPrefix(t, tag+"-rc."); ok {
			if i, err := strconv.Atoi(rest); err == nil && i > n {
				n = i
			}
		}
	}
	return n + 1
}

// sub runs a praguec command in this process, as the release would run it
// from a shell.
func sub(args ...string) (string, string, int) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return out.String(), errb.String(), code
}

func gitOut(args ...string) (string, error) {
	var errb bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Stderr = &errb
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return string(out), nil
}

func sortedSet(xs []string) []string {
	out := slices.Clone(xs)
	slices.Sort(out)
	out = slices.Compact(out)
	if out == nil {
		out = []string{}
	}
	return out
}
