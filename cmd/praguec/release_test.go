package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func releaseJSON(t *testing.T, dir string, args ...string) (releaseReport, string, int) {
	t.Helper()
	out, stderr, code := runIn(t, dir, append([]string{"mod", "release", "--format", "json"}, args...)...)
	var r releaseReport
	if code == exitOK {
		if err := json.Unmarshal([]byte(out), &r); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	return r, stderr, code
}

func edit(t *testing.T, repo, file, old, new string) {
	t.Helper()
	p := filepath.Join(repo, file)
	b, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(b), old) {
		t.Fatalf("%s lacks %q", file, old)
	}
	os.WriteFile(p, []byte(strings.Replace(string(b), old, new, 1)), 0o644)
}

// Each kind of change picks its bump, as breaking classifies it.
func TestReleaseBumps(t *testing.T) {
	const info, rate = "schemas/currency-info.prague", "schemas/exchange-rate.prague"
	for _, tc := range []struct {
		name    string
		change  func(t *testing.T, repo string)
		args    []string
		bump    string
		version string
		check   func(t *testing.T, p releasePlan)
	}{
		{"a doc comment", func(t *testing.T, repo string) {
			edit(t, repo, info, "table CurrencyInfo", "/// A currency.\ntable CurrencyInfo")
		}, nil, "patch", "1.0.1", func(t *testing.T, p releasePlan) {
			if !slices.Equal(p.Doc, []string{info}) || !slices.Equal(p.Affected, []string{rate}) {
				t.Errorf("doc %v affected %v", p.Doc, p.Affected)
			}
		}},
		{"a comment", func(t *testing.T, repo string) {
			edit(t, repo, rate, "table ExchangeRate", "// rates\ntable ExchangeRate")
		}, nil, "patch", "1.0.1", func(t *testing.T, p releasePlan) {
			if !slices.Equal(p.Other, []string{rate}) || len(p.Affected) != 0 {
				t.Errorf("other %v affected %v", p.Other, p.Affected)
			}
		}},
		{"a new file", func(t *testing.T, repo string) {
			writeSchema(t, repo, "schemas/zone.prague", "revision 1;\nnamespace Contracts;\ntable Zone { key int64 id = 1; }\n")
		}, nil, "patch", "1.0.1", func(t *testing.T, p releasePlan) {
			if !slices.Equal(p.New, []string{"schemas/zone.prague"}) || len(p.Declarations) != 0 {
				t.Errorf("new %v declarations %v", p.New, p.Declarations)
			}
		}},
		{"a new field", func(t *testing.T, repo string) {
			edit(t, repo, info, "string name = 2;", "string name = 2; string symbol = 3;")
		}, nil, "minor", "1.1.0", func(t *testing.T, p releasePlan) {
			if !slices.Equal(p.Declarations, []string{info}) {
				t.Errorf("declarations %v", p.Declarations)
			}
		}},
		{"a removed field", func(t *testing.T, repo string) {
			edit(t, repo, info, " string name = 2;", "")
		}, nil, "major", "2.0.0", func(t *testing.T, p releasePlan) {
			if len(p.Breaks) == 0 || !strings.Contains(p.Message, "Breaking (source level):") ||
				!slices.Equal(p.Declarations, []string{info}) || len(p.Other) != 0 {
				t.Errorf("breaks %v declarations %v other %v\n%s", p.Breaks, p.Declarations, p.Other, p.Message)
			}
		}},
		{"a rename at wire level", func(t *testing.T, repo string) {
			edit(t, repo, info, "string name = 2;", "string title = 2;")
		}, []string{"--level", "wire"}, "minor", "1.1.0", func(t *testing.T, p releasePlan) {
			if len(p.Breaks) != 0 || !slices.Equal(p.Declarations, []string{info}) {
				t.Errorf("breaks %v declarations %v", p.Breaks, p.Declarations)
			}
		}},
		{"a rename at source level", func(t *testing.T, repo string) {
			edit(t, repo, info, "string name = 2;", "string title = 2;")
		}, nil, "major", "2.0.0", nil},
		{"nothing, forced", func(*testing.T, string) {}, []string{"--force"}, "patch", "1.0.1", nil},
		{"a prerelease", func(t *testing.T, repo string) {
			edit(t, repo, info, "string name = 2;", "string name = 2; string symbol = 3;")
		}, []string{"--prerelease"}, "minor", "1.1.0-rc.1", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, _ := producerRepo(t)
			tc.change(t, repo)
			r, stderr, code := releaseJSON(t, repo, tc.args...)
			if code != exitOK || len(r.Releases) != 1 {
				t.Fatalf("exit %d, %d releases\n%s", code, len(r.Releases), stderr)
			}
			p := r.Releases[0]
			if p.Bump != tc.bump || p.Version != tc.version || p.Tag != "schemas/v"+tc.version || p.Last != "schemas/v1.0.0" || p.Module != modPath {
				t.Errorf("%+v", p)
			}
			if !strings.HasPrefix(p.Message, p.Tag+"\n\nVersion: `"+p.Tag+"`\n") {
				t.Errorf("message:\n%s", p.Message)
			}
			if tc.check != nil {
				tc.check(t, p)
			}
		})
	}
}

func TestReleaseNothingChanged(t *testing.T) {
	repo, _ := producerRepo(t)
	r, _, code := releaseJSON(t, repo)
	if code != exitOK || r.Released || len(r.Skipped) != 1 || !strings.Contains(r.Skipped[0].Reason, "nothing in schemas changed since schemas/v1.0.0") {
		t.Fatalf("exit %d %+v", code, r)
	}
	out, _, _ := runIn(t, repo, "mod", "release")
	if out != "### schemas: nothing in `schemas` changed since `schemas/v1.0.0`, nothing to tag\n" {
		t.Errorf("markdown: %q", out)
	}
}

// --tag creates the annotated tags, rc after rc, and pushes nothing.
func TestReleaseTags(t *testing.T) {
	repo, gitRun := producerRepo(t)
	edit(t, repo, "schemas/currency-info.prague", "string name = 2;", "string name = 2; string symbol = 3;")
	gitRun("commit", "-qam", "symbol")
	for _, want := range []string{"schemas/v1.1.0-rc.1", "schemas/v1.1.0-rc.2"} {
		r, stderr, code := releaseJSON(t, repo, "--prerelease", "--tag")
		if code != exitOK || len(r.Releases) != 1 || r.Releases[0].Tag != want {
			t.Fatalf("exit %d %+v\n%s", code, r, stderr)
		}
		if msg := gitRun("tag", "-l", "--format=%(contents)", want); !strings.HasPrefix(msg, want+"\n\nVersion: `"+want+"`\nDeclarations changed:\n- `schemas/currency-info.prague`") {
			t.Errorf("annotation:\n%s", msg)
		}
	}
	r, _, _ := releaseJSON(t, repo, "--tag")
	if r.Releases[0].Tag != "schemas/v1.1.0" {
		t.Errorf("stable: %+v", r.Releases[0])
	}
}

func TestReleaseFirstAndOnly(t *testing.T) {
	repo, gitRun := producerRepo(t)
	gitRun("tag", "-d", "schemas/v1.0.0")
	r, _, code := releaseJSON(t, repo, "--first", "0.1.0")
	if code != exitOK || len(r.Releases) != 1 || r.Releases[0].Bump != "first" || r.Releases[0].Tag != "schemas/v0.1.0" || r.Releases[0].Last != "" {
		t.Fatalf("exit %d %+v", code, r)
	}
	writeSchema(t, repo, "prague.mod", "module github.com/acme/currency\n\nprague 1\n\npublish schemas\npublish extra\n")
	writeSchema(t, repo, "extra/x.prague", "revision 1;\nnamespace X;\ntable X { key int64 id = 1; }\n")
	r, _, _ = releaseJSON(t, repo, "--only", "extra")
	if len(r.Releases) != 1 || r.Releases[0].Tag != "extra/v1.0.0" || len(r.Skipped) != 1 || r.Skipped[0].Dir != "schemas" {
		t.Errorf("%+v", r)
	}
	if _, stderr, code := releaseJSON(t, repo, "--only", "nope"); code != exitUsage || !strings.Contains(stderr, `"nope"`) {
		t.Errorf("exit %d %s", code, stderr)
	}
}

// A folder that does not check is never tagged, nor is any other.
func TestReleaseRefusesWhatDoesNotCheck(t *testing.T) {
	repo, gitRun := producerRepo(t)
	edit(t, repo, "schemas/currency-info.prague", "string name = 2;", "strin name = 2;")
	_, stderr, code := releaseJSON(t, repo, "--tag", "--force")
	if code != exitDiags || !strings.Contains(stderr, "schemas does not check") {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	if tags := gitRun("tag", "-l"); tags != "schemas/v1.0.0" {
		t.Errorf("tags: %s", tags)
	}
}

// A table with several tagless header members, as tenancy's PlatformSetting:
// a change to the headers' docs is a patch. The members all read tag 0, and
// pairing them by it reported three breaks and released a major.
func TestReleaseHeaderDocsAreAPatch(t *testing.T) {
	const setting = "schemas/setting.prague"
	for _, tc := range []struct {
		name, old, new, bump, version string
	}{
		{"header docs", `doc: "The type."`, `doc: "Which type of setting."`, "patch", "1.1.1"},
		{"a header string", `"setting-type"`, `"x-setting-type"`, "major", "2.0.0"},
		{"a renamed header member", "uuid setting_type", "uuid kind", "major", "2.0.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, gitRun := producerRepo(t)
			writeSchema(t, repo, setting, `revision 1;
namespace Contracts;
table PlatformSetting {
  key int64 id = 1;
  string value = 2;
  int32 schema_version [header("schema-version", doc: "The version.")];
  uuid setting_type [header("setting-type", doc: "The type.")];
  string tenant_id [header("tenant-id")];
}
`)
			gitRun("add", "-A")
			gitRun("commit", "-q", "-m", "settings")
			gitRun("tag", "schemas/v1.1.0")
			edit(t, repo, setting, tc.old, tc.new)
			r, stderr, code := releaseJSON(t, repo)
			if code != exitOK || len(r.Releases) != 1 {
				t.Fatalf("exit %d, %d releases\n%s", code, len(r.Releases), stderr)
			}
			if p := r.Releases[0]; p.Bump != tc.bump || p.Version != tc.version {
				t.Errorf("bump %s to %s, want %s to %s; breaks %v\n%s", p.Bump, p.Version, tc.bump, tc.version, p.Breaks, p.Message)
			}
		})
	}
}
