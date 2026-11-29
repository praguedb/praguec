package mod

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	f, err := Parse("prague.mod", []byte(`module github.com/acme/bo // ours
prague 1

require github.com/acme/currency/schemas currency-manager-schemas/v1.0.0
require (
	git.example.com/team/shared.git/core v2.1.0
)

replace github.com/acme/currency/schemas => ../currency/schemas
`))
	if err != nil {
		t.Fatal(err)
	}
	if f.Module != "github.com/acme/bo" || f.Prague != 1 || len(f.Requires) != 2 || f.Requires[1].Ref != "v2.1.0" {
		t.Errorf("%+v", f)
	}
	if len(f.Replaces) != 1 || f.ReplaceDir(f.Replaces[0]) != filepath.Join(must(filepath.Abs("..")), "currency", "schemas") {
		t.Errorf("replace: %+v", f.Replaces)
	}
	again, err := Parse("prague.mod", f.Format())
	if err != nil || len(again.Requires) != 2 || again.Module != f.Module || len(again.Replaces) != 1 {
		t.Errorf("Format does not round-trip: %v\n%s", err, f.Format())
	}
	for src, says := range map[string]string{
		"require schemas v1\n": "not a module path",
		"require github.com/a/b v1\nrequire github.com/a/b v2\n": "already required",
		"require (\ngithub.com/a/b v1\n":                         "not closed",
		"exclude x v1\n":                                         "unknown directive",
		"replace github.com/a/b => b\n":                          "starting with ./ or ../",
		"prague one\n":                                           "prague <revision>",
	} {
		if _, err := Parse("prague.mod", []byte(src)); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%q: %v, want %q", src, err, says)
		}
	}
}

func TestRepo(t *testing.T) {
	for path, want := range map[string][2]string{
		"github.com/acme/currency/schemas":     {"https://github.com/acme/currency.git", "schemas"},
		"github.com/acme/currency":             {"https://github.com/acme/currency.git", ""},
		"git.example.com/team/shared.git/core": {"https://git.example.com/team/shared.git", "core"},
	} {
		url, sub, err := Repo(path)
		if err != nil || url != want[0] || sub != want[1] {
			t.Errorf("%s: %s %q %v", path, url, sub, err)
		}
	}
	if _, _, err := Repo("git.example.com/team/shared/core"); err == nil {
		t.Error("an unknown host with no .git segment resolved")
	}
}

func TestNewerRef(t *testing.T) {
	for _, tc := range []struct {
		a, b  string
		newer bool
	}{
		{"v1.2.0", "v1.1.9", true},
		{"schemas/v1.10.0", "schemas/v1.9.0", true},
		{"v2", "v1.9.9", true},
		{"v1.0.0", "v1.0.0", false},
		{"v1.0.0", "v1.0.1", false},
		{"currency-manager-schemas/v1.0.0-rc.3", "currency-manager-schemas/v1.0.0-rc.2", true},
		{"v1.0.0-rc.10", "v1.0.0-rc.9", true},
		{"v1.0.0", "v1.0.0-rc.9", true},
		{"v1.0.0-rc.9", "v1.0.0", false},
		{"v1.0.0-alpha", "v1.0.0-1", true},
		{"v1.0.0-rc.1.1", "v1.0.0-rc.1", true},
		{"v1.0.0+build.2", "v1.0.0+build.1", false},
	} {
		if got, err := newerRef(tc.a, tc.b); err != nil || got != tc.newer {
			t.Errorf("%s > %s: %v %v", tc.a, tc.b, got, err)
		}
	}
	if _, err := newerRef("main", "v1.0.0"); err == nil {
		t.Error("a branch compared with a version")
	}
	if _, err := newerRef("dev1", "dev2"); err == nil {
		t.Error("a branch read as a version")
	}
	if _, err := newerRef("a/v1.0.0", "b/v1.1.0"); err == nil {
		t.Error("two prefixes compared")
	}
}

func TestLockRoundTrips(t *testing.T) {
	dir := t.TempDir()
	l, err := ReadLock(filepath.Join(dir, FileName))
	if err != nil || len(l.Entries) != 0 {
		t.Fatal(err)
	}
	l.Entries[LockKey{"github.com/b/c", "v1"}] = LockEntry{Commit: strings.Repeat("b", 40), Hash: "sha256:2"}
	l.Entries[LockKey{"github.com/a/b", "v1"}] = LockEntry{Commit: strings.Repeat("a", 40), Hash: "sha256:1"}
	if wrote, err := l.Write(); err != nil || !wrote {
		t.Fatal(err)
	}
	if wrote, _ := l.Write(); wrote {
		t.Error("an unchanged lock was rewritten")
	}
	again, err := ReadLock(filepath.Join(dir, FileName))
	if err != nil || len(again.Entries) != 2 || again.Entries[LockKey{"github.com/a/b", "v1"}].Hash != "sha256:1" {
		t.Errorf("%v %+v", err, again)
	}
	if !strings.HasPrefix(string(l.Format()), lockHeader+"\ngithub.com/a/b v1 ") {
		t.Errorf("not sorted:\n%s", l.Format())
	}
}

func must(s string, err error) string {
	if err != nil {
		panic(err)
	}
	return s
}

func TestPublish(t *testing.T) {
	f, err := Parse("prague.mod", []byte("module github.com/acme/bo\n\nprague 1\n\npublish (\n\tschemas/platform\n\tsettings\n)\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.PublishedPath(f.Publishes[0]); got != "github.com/acme/bo/schemas/platform" || !f.PublishesDir("settings") || f.PublishesDir("schemas") {
		t.Errorf("%s %v", got, f.Publishes)
	}
	if again, err := Parse("prague.mod", []byte(f.Format())); err != nil || len(again.Publishes) != 2 {
		t.Errorf("round trip: %v\n%s", err, f.Format())
	}
	for _, bad := range []string{
		"prague 1\npublish schemas\n",                               // no module line
		"module github.com/a/b\nprague 1\npublish ../x\n",           // outside the repository
		"module github.com/a/b\nprague 1\npublish ./x\n",            // not a clean path
		"module github.com/a/b\nprague 1\npublish a\npublish a/b\n", // nested
		"module github.com/a/b\nprague 1\npublish a\npublish a\n",   // twice
	} {
		if _, err := Parse("prague.mod", []byte(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestPseudoVersions(t *testing.T) {
	when := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
	c := "0123456789abcdef0123456789abcdef01234567"
	for _, tc := range []struct{ base, want string }{
		{"", "v0.0.0-20261129080000-0123456789ab"},
		{"v1.2.3", "v1.2.4-0.20261129080000-0123456789ab"},
		{"v1.0.0-rc.3", "v1.0.0-rc.3.0.20261129080000-0123456789ab"},
	} {
		got := pseudoVersion(tc.base, when, c)
		if got != tc.want || pseudoCommit(got) != c[:12] {
			t.Errorf("%q: %s", tc.base, got)
		}
		if tc.base != "" && CompareVersions(got, tc.base) <= 0 {
			t.Errorf("%s is not after %s", got, tc.base)
		}
	}
	if CompareVersions("v1.2.4-0.20261129080000-0123456789ab", "v1.2.4") >= 0 {
		t.Error("a pseudo-version is not before the release it leads to")
	}
	if Latest([]string{"v1.0.0", "v1.1.0-rc.1"}) != "v1.0.0" || Latest([]string{"v1.1.0-rc.1"}) != "v1.1.0-rc.1" {
		t.Error("latest")
	}
}
