package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const modPath = "github.com/acme/currency/schemas"

// producerRepo is a git repository holding a schema module in schemas/,
// published from the root prague.mod, whose exchange-rate file imports its
// sibling by its short name, tagged schemas/v1.0.0. Git is told the module's https URL is this directory, so
// nothing reaches the network.
func producerRepo(t *testing.T) (repo string, gitRun func(...string) string) {
	t.Helper()
	repo = t.TempDir()
	gitRun = func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@example.com")
	t.Setenv("GIT_CONFIG_COUNT", "2")
	url := "file://" + filepath.ToSlash(repo)
	if !strings.HasPrefix(filepath.ToSlash(repo), "/") {
		url = "file:///" + filepath.ToSlash(repo) // C:/... on Windows
	}
	t.Setenv("GIT_CONFIG_KEY_0", "url."+url+".insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_0", "https://github.com/acme/currency.git")
	t.Setenv("GIT_CONFIG_KEY_1", "uploadpack.allowAnySHA1InWant")
	t.Setenv("GIT_CONFIG_VALUE_1", "true")
	t.Setenv("PRAGUE_MODCACHE", filepath.Join(t.TempDir(), "cache"))
	t.Setenv("PRAGUE_OFFLINE", "")
	gitRun("init", "-q", "-b", "main")
	writeSchema(t, repo, "schemas/currency-info.prague", `revision 1;
namespace Contracts;
enum Currency : uint16 { UNKNOWN = 0; USD = 1; }
table CurrencyInfo [topic("finance.currency.v1")] { key uint16 number = 1; string name = 2; }
`)
	writeSchema(t, repo, "schemas/exchange-rate.prague", `revision 1;
namespace Contracts;
import "currency-info.prague";
table ExchangeRate {
  key int64 id = 1;
  Currency quote = 2 [references(CurrencyInfo)];
}
`)
	writeSchema(t, repo, "README.md", "not part of the module\n")
	writeSchema(t, repo, "prague.mod", "module github.com/acme/currency\n\nprague 1\n\npublish schemas\n")
	gitRun("add", "-A")
	gitRun("commit", "-q", "-m", "v1")
	gitRun("tag", "schemas/v1.0.0")
	return repo, gitRun
}

func consumer(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeSchema(t, dir, "prague.mod", "module github.com/acme/bo/caches\n\nprague 1\n\nrequire "+modPath+" v1.0.0\n")
	writeSchema(t, dir, "caches/bo.prague", `revision 1;
namespace Bo;
import "`+modPath+`/exchange-rate.prague";
import "`+modPath+`/currency-info.prague";
view ExchangeRate of Contracts.ExchangeRate { id; quote [index]; }
view CurrencyInfo of CurrencyInfo { number; name; }
client Bo { consume ExchangeRate; consume CurrencyInfo; }
`)
	return dir
}

func runIn(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()
	t.Chdir(dir)
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return out.String(), errb.String(), code
}

func TestARemoteModuleResolvesAtItsTag(t *testing.T) {
	_, gitRun := producerRepo(t)
	dir := consumer(t)

	_, stderr, code := runIn(t, dir, "check", "caches")
	if code != exitOK {
		t.Fatalf("check: exit %d\n%s", code, stderr)
	}
	lock, err := os.ReadFile(filepath.Join(dir, "prague.lock"))
	if err != nil {
		t.Fatal(err)
	}
	commit := gitRun("rev-parse", "HEAD")
	if !strings.Contains(string(lock), modPath+" v1.0.0 "+commit+" sha256:") {
		t.Errorf("prague.lock:\n%s", lock)
	}

	// The consumer's views only: Currency is the remote module's, and comes
	// from its package.
	none := filepath.Join(dir, "gen-none")
	if _, stderr, code := runIn(t, dir, "generate", "-o", none, "caches"); code != exitOK {
		t.Fatalf("generate: exit %d\n%s", code, stderr)
	}
	if names, _ := os.ReadDir(none); len(names) != 3 {
		t.Errorf("default wrote %v", names)
	}
	// generate=used on the require: no package, so the views and what they
	// use, the Currency enum; not the module's tables.
	writeSchema(t, dir, "prague.mod", "prague 1\nrequire "+modPath+" v1.0.0 generate=used\n")
	out := filepath.Join(dir, "gen")
	if _, stderr, code := runIn(t, dir, "generate", "-o", out, "caches"); code != exitOK {
		t.Fatalf("generate: exit %d\n%s", code, stderr)
	}
	names, _ := os.ReadDir(out)
	var got []string
	for _, n := range names {
		got = append(got, n.Name())
	}
	if strings.Join(got, ",") != "BoClient.cs,Currency.cs,CurrencyInfo.cs,ExchangeRate.cs" {
		t.Errorf("generated %v", got)
	}
	cs, _ := os.ReadFile(filepath.Join(out, "ExchangeRate.cs"))
	if !strings.Contains(string(cs), "DataCacheForeignKey<global::Bo.CurrencyInfo>") || strings.Contains(string(cs), "DataCacheIndex") {
		t.Errorf("ExchangeRate.cs:\n%s", cs)
	}

	// A moved tag is not followed: the lock's commit is what builds, even
	// with the cache gone.
	writeSchema(t, filepath.Join(gitRun("rev-parse", "--show-toplevel")), "schemas/currency-info.prague", "revision 1;\nnamespace Contracts;\n")
	gitRun("commit", "-q", "-am", "breaks everything")
	gitRun("tag", "-f", "schemas/v1.0.0")
	os.RemoveAll(os.Getenv("PRAGUE_MODCACHE"))
	if _, stderr, code := runIn(t, dir, "check", "caches"); code != exitOK {
		t.Errorf("after the tag moved: exit %d\n%s", code, stderr)
	}
	if again, _ := os.ReadFile(filepath.Join(dir, "prague.lock")); !bytes.Equal(again, lock) {
		t.Errorf("the lock changed:\n%s", again)
	}

	// mod download -update follows it, and then the schema is what broke.
	if _, stderr, code := runIn(t, dir, "mod", "download", "-update"); code != exitOK || !strings.Contains(stderr, "praguec: updated ") {
		t.Fatalf("mod download -update: exit %d\n%s", code, stderr)
	}
	if _, stderr, code := runIn(t, dir, "check", "caches"); code != exitDiags || !strings.Contains(stderr, modPath+"@v1.0.0/") {
		t.Errorf("after following the tag: exit %d\n%s", code, stderr)
	}
}

func TestOfflineNeedsTheLockAndTheCache(t *testing.T) {
	producerRepo(t)
	dir := consumer(t)
	if _, stderr, code := runIn(t, dir, "check", "--offline", "caches"); code != exitNotCached || !strings.Contains(stderr, "not in prague.lock") {
		t.Errorf("offline without a lock: exit %d\n%s", code, stderr)
	}
	if _, stderr, code := runIn(t, dir, "mod", "download"); code != exitOK {
		t.Fatalf("mod download: %s", stderr)
	}
	t.Setenv("PRAGUE_OFFLINE", "1")
	if _, stderr, code := runIn(t, dir, "check", "caches"); code != exitOK {
		t.Errorf("offline with a lock and a cache: exit %d\n%s", code, stderr)
	}
}

func TestAnEditedCacheIsRefused(t *testing.T) {
	producerRepo(t)
	dir := consumer(t)
	if _, stderr, code := runIn(t, dir, "check", "caches"); code != exitOK {
		t.Fatalf("check: %s", stderr)
	}
	matches, _ := filepath.Glob(filepath.Join(os.Getenv("PRAGUE_MODCACHE"), "github.com/acme/currency/schemas@*", "currency-info.prague"))
	if len(matches) != 1 {
		t.Fatalf("cache: %v", matches)
	}
	os.WriteFile(matches[0], []byte("revision 1;\nnamespace Contracts;\n"), 0o644)
	if _, stderr, code := runIn(t, dir, "check", "caches"); code != exitUsage || !strings.Contains(stderr, "the cache was changed") {
		t.Errorf("exit %d\n%s", code, stderr)
	}
}

func TestModTidyAndRequire(t *testing.T) {
	producerRepo(t)
	dir := t.TempDir()
	writeSchema(t, dir, "bo.prague", "revision 1;\nnamespace Bo;\nimport \""+modPath+"/currency-info.prague\";\nview C of CurrencyInfo { number; }\n")
	if _, stderr, code := runIn(t, dir, "mod", "init", "github.com/acme/bo"); code != exitOK {
		t.Fatal(stderr)
	}
	if _, stderr, code := runIn(t, dir, "mod", "tidy"); code != exitDiags || !strings.Contains(stderr, "is in no required module") {
		t.Errorf("tidy with a missing require: exit %d\n%s", code, stderr)
	}
	if _, stderr, code := runIn(t, dir, "check", "bo.prague"); code != exitDiags || !strings.Contains(stderr, "names a remote module") {
		t.Errorf("check with a missing require: exit %d\n%s", code, stderr)
	}
	if _, stderr, code := runIn(t, dir, "mod", "require", modPath, "v1.0.0"); code != exitOK {
		t.Fatalf("require: %s", stderr)
	}
	if _, stderr, code := runIn(t, dir, "check", "bo.prague"); code != exitOK {
		t.Errorf("check: exit %d\n%s", code, stderr)
	}
	writeSchema(t, dir, "bo.prague", "revision 1;\nnamespace Bo;\n")
	out, stderr, code := runIn(t, dir, "mod", "tidy")
	mf, _ := os.ReadFile(filepath.Join(dir, "prague.mod"))
	if code != exitOK || !strings.Contains(out, "dropped") || strings.Contains(string(mf), "require") {
		t.Errorf("tidy: exit %d %s%s\n%s", code, out, stderr, mf)
	}
}

// A replace builds the consumer against a local checkout of the producer:
// no fetch, offline or not, nothing written to prague.lock, and diagnostics
// that name the checkout's own files.
func TestAReplaceBuildsAgainstALocalCheckout(t *testing.T) {
	repo, _ := producerRepo(t)
	dir := consumer(t)
	// The unpushed change: a member the consumer's view now selects.
	writeSchema(t, repo, "schemas/currency-info.prague", `revision 1;
namespace Contracts;
enum Currency : uint16 { UNKNOWN = 0; USD = 1; }
table CurrencyInfo { key uint16 number = 1; string name = 2; string symbol = 3; }
`)
	writeSchema(t, dir, "prague.mod", "prague 1\n\nrequire "+modPath+" v1.0.0\n\nreplace "+modPath+" => "+filepath.ToSlash(filepath.Join(repo, "schemas"))+"\n")
	writeSchema(t, dir, "caches/bo.prague", `revision 1;
namespace Bo;
import "`+modPath+`/exchange-rate.prague";
import "`+modPath+`/currency-info.prague";
view ExchangeRate of Contracts.ExchangeRate { id; quote [index]; }
view CurrencyInfo of CurrencyInfo { number; name; symbol; }
`)
	if _, stderr, code := runIn(t, dir, "check", "--offline", "caches"); code != exitOK {
		t.Fatalf("check: exit %d\n%s", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "prague.lock")); err == nil {
		lock, _ := os.ReadFile(filepath.Join(dir, "prague.lock"))
		if strings.Contains(string(lock), modPath) {
			t.Errorf("a replaced module was locked:\n%s", lock)
		}
	}
	writeSchema(t, repo, "schemas/currency-info.prague", "revision 1;\nnamespace Contracts;\nenum Currency : uint16 { UNKNOWN = 0; }\ntable CurrencyInfo { key uint16 number = 1; }\n")
	_, stderr, code := runIn(t, dir, "check", "caches")
	if code != exitDiags || !strings.Contains(stderr, filepath.Join(repo, "schemas")) {
		t.Errorf("a broken checkout: exit %d\n%s", code, stderr)
	}

	// --replace, for one run, over a prague.mod without a replace.
	writeSchema(t, repo, "schemas/currency-info.prague", "revision 1;\nnamespace Contracts;\nenum Currency : uint16 { UNKNOWN = 0; USD = 1; }\ntable CurrencyInfo { key uint16 number = 1; string name = 2; string symbol = 3; }\n")
	writeSchema(t, dir, "prague.mod", "prague 1\n\nrequire "+modPath+" v1.0.0\n")
	if _, stderr, code := runIn(t, dir, "check", "--offline", "--replace", modPath+"="+filepath.Join(repo, "schemas"), "caches"); code != exitOK {
		t.Errorf("--replace: exit %d\n%s", code, stderr)
	}
	if _, stderr, code := runIn(t, dir, "check", "--replace", "nope", "caches"); code != exitUsage || !strings.Contains(stderr, "module=dir") {
		t.Errorf("a malformed --replace: exit %d\n%s", code, stderr)
	}

	writeSchema(t, dir, "prague.mod", "prague 1\nreplace "+modPath+" => schemas\n")
	if _, stderr, code := runIn(t, dir, "check", "caches"); code != exitUsage || !strings.Contains(stderr, "starting with ./ or ../") {
		t.Errorf("a bare replace dir: exit %d\n%s", code, stderr)
	}
}

// One prague.mod per repository: one below another is refused, and so are
// inputs under two unrelated ones.
func TestOnePragueModPerRepository(t *testing.T) {
	producerRepo(t)
	dir := consumer(t)
	writeSchema(t, dir, "caches/prague.mod", "prague 1\n")
	if _, stderr, code := runIn(t, dir, "check", "caches"); code != exitUsage || !strings.Contains(stderr, "a repository has one prague.mod") {
		t.Errorf("nested: exit %d\n%s", code, stderr)
	}
	os.Remove(filepath.Join(dir, "caches/prague.mod"))
	other := t.TempDir()
	writeSchema(t, other, "prague.mod", "prague 1\n")
	writeSchema(t, other, "p.prague", "revision 1;\nnamespace P;\nrecord R { string a = 1; }\n")
	if _, stderr, code := runIn(t, dir, "check", "caches", filepath.Join(other, "p.prague")); code != exitUsage || !strings.Contains(stderr, "two repositories") {
		t.Errorf("two repositories: exit %d\n%s", code, stderr)
	}
}

// A repository that publishes folders and consumes modules: its own
// published folders are imported by their module paths and read from the
// working tree, one lock at the root holds only remote modules, a published
// folder may not import a sibling one, and each run generates exactly its
// files.
func TestPublishedFoldersResolveLocally(t *testing.T) {
	producerRepo(t)
	root := t.TempDir()
	mf := "module github.com/acme/bo\n\nprague 1\n\npublish (\n\tschemas/platform\n\tschemas/settings\n)\n\nrequire " + modPath + " v1.0.0%s\n"
	writeSchema(t, root, "prague.mod", fmt.Sprintf(mf, ""))
	writeSchema(t, root, "schemas/platform/kind.prague", "revision 1;\nnamespace Platform;\nenum Kind { UNKNOWN = 0; B2B = 1; }\n")
	writeSchema(t, root, "schemas/platform/operator.prague", `revision 1;
namespace Platform;
import "kind.prague";
table OperatorInfo { key int64 id = 1; string name = 2; Kind kind = 3; }
`)
	writeSchema(t, root, "schemas/settings/s.prague", "revision 1;\nnamespace Settings;\nrecord S { string a = 1; }\n")
	writeSchema(t, root, "funds/funds.prague", `revision 1;
namespace Funds;
import "`+modPath+`/currency-info.prague";
import "`+modPath+`/exchange-rate.prague";
import "github.com/acme/bo/schemas/platform/operator.prague";
view CurrencyInfo of Contracts.CurrencyInfo { number; name; }
view ExchangeRate of Contracts.ExchangeRate { id; quote; }
view OperatorInfo of Platform.OperatorInfo { id; kind; }
`)

	// The platform file reached both by -I and by its module path: one file.
	if _, stderr, code := runIn(t, root, "check", "-I", "schemas/platform", "funds", "schemas/platform"); code != exitOK {
		t.Fatalf("check: exit %d\n%s", code, stderr)
	}
	lock, _ := os.ReadFile(filepath.Join(root, "prague.lock"))
	if !strings.Contains(string(lock), modPath+" v1.0.0 ") || strings.Contains(string(lock), "acme/bo") {
		t.Errorf("root lock:\n%s", lock)
	}

	gen := func(args ...string) string {
		t.Helper()
		out := t.TempDir()
		if _, stderr, code := runIn(t, root, append([]string{"generate", "-o", out, "-I", "schemas/platform"}, args...)...); code != exitOK {
			t.Fatalf("generate %v: exit %d\n%s", args, code, stderr)
		}
		entries, _ := os.ReadDir(out)
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		return strings.Join(names, ",")
	}
	// Only the files given: not Currency (remote), not Kind (another file of
	// the platform folder), not the platform's table.
	if got := gen("funds"); got != "CurrencyInfo.cs,ExchangeRate.cs,OperatorInfo.cs" {
		t.Errorf("generate funds: %s", got)
	}
	if got := gen("schemas/platform/operator.prague"); got != "OperatorInfo.cs" {
		t.Errorf("generate operator: %s", got)
	}
	// The opt-in for a remote module without a package.
	writeSchema(t, root, "prague.mod", fmt.Sprintf(mf, " generate=used"))
	if got := gen("funds"); got != "Currency.cs,CurrencyInfo.cs,ExchangeRate.cs,OperatorInfo.cs" {
		t.Errorf("generate=used: %s", got)
	}

	// A published folder importing its sibling is refused.
	writeSchema(t, root, "schemas/settings/s.prague", "revision 1;\nnamespace Settings;\nimport \"github.com/acme/bo/schemas/platform/kind.prague\";\nrecord S { Platform.Kind a = 1; }\n")
	if _, stderr, code := runIn(t, root, "check", "schemas/settings"); code != exitDiags || !strings.Contains(stderr, "PRAGUEC0109") {
		t.Errorf("sibling import: exit %d\n%s", code, stderr)
	}
}

// Versions are tags under the folder's prefix: listed by semver, latest
// prefers a release, a branch becomes a pseudo-version that builds, and a
// tag whose prague.mod does not publish the folder is not a version.
func TestVersionsAndPseudoVersions(t *testing.T) {
	repo, gitRun := producerRepo(t)
	writeSchema(t, repo, "schemas/extra.prague", "revision 1;\nnamespace Contracts;\nrecord Extra { string a = 1; }\n")
	gitRun("add", "-A")
	gitRun("commit", "-q", "-m", "rc")
	gitRun("tag", "schemas/v1.1.0-rc.1")
	gitRun("tag", "other/v9.0.0")
	writeSchema(t, repo, "schemas/more.prague", "revision 1;\nnamespace Contracts;\nrecord More { string a = 1; }\n")
	gitRun("add", "-A")
	gitRun("commit", "-q", "-m", "main")

	dir := consumer(t)
	if out, stderr, code := runIn(t, dir, "mod", "versions", modPath); code != exitOK || out != "v1.0.0\nv1.1.0-rc.1\n" {
		t.Errorf("versions: exit %d %q\n%s", code, out, stderr)
	}
	if _, stderr, code := runIn(t, dir, "mod", "require", modPath+"@latest"); code != exitOK {
		t.Fatalf("@latest: exit %d\n%s", code, stderr)
	}
	if mf, _ := os.ReadFile(filepath.Join(dir, "prague.mod")); !strings.Contains(string(mf), modPath+" v1.0.0\n") {
		t.Errorf("@latest wrote\n%s", mf)
	}
	if _, stderr, code := runIn(t, dir, "mod", "require", modPath+"@main"); code != exitOK {
		t.Fatalf("@main: exit %d\n%s", code, stderr)
	}
	mf, _ := os.ReadFile(filepath.Join(dir, "prague.mod"))
	head := gitRun("rev-parse", "HEAD")
	if !strings.Contains(string(mf), modPath+" v1.1.0-rc.1.0.") || !strings.Contains(string(mf), "-"+head[:12]+"\n") {
		t.Errorf("@main wrote\n%s", mf)
	}
	if _, stderr, code := runIn(t, dir, "check", "caches"); code != exitOK {
		t.Errorf("check at the pseudo-version: exit %d\n%s", code, stderr)
	}
	// A fresh cache resolves the pseudo-version through the lock.
	t.Setenv("PRAGUE_MODCACHE", filepath.Join(t.TempDir(), "cache"))
	if _, stderr, code := runIn(t, dir, "check", "caches"); code != exitOK {
		t.Errorf("pseudo-version in a fresh cache: exit %d\n%s", code, stderr)
	}

	// The module-line check: a tag whose prague.mod does not publish schemas.
	writeSchema(t, repo, "prague.mod", "module github.com/acme/currency\n\nprague 1\n\npublish other\n")
	os.MkdirAll(filepath.Join(repo, "other"), 0o755)
	gitRun("add", "-A")
	gitRun("commit", "-q", "-m", "unpublish")
	gitRun("tag", "schemas/v2.0.0")
	if _, stderr, code := runIn(t, dir, "mod", "require", modPath, "v2.0.0"); code != exitUsage || !strings.Contains(stderr, "does not publish this module; it needs `module github.com/acme/currency` and `publish schemas`") {
		t.Errorf("unpublished tag: exit %d\n%s", code, stderr)
	}
	if mf2, _ := os.ReadFile(filepath.Join(dir, "prague.mod")); string(mf2) != string(mf) {
		t.Errorf("a refused require changed prague.mod:\n%s", mf2)
	}
}

func TestModPublished(t *testing.T) {
	dir := t.TempDir()
	writeSchema(t, dir, "prague.mod", "module github.com/acme/bo\n\nprague 1\n\npublish (\n\tschemas/platform\n\tsettings\n)\n")
	out, stderr, code := runIn(t, dir, "mod", "published", "-format", "json")
	want := `[
  {
    "dir": "schemas/platform",
    "module": "github.com/acme/bo/schemas/platform",
    "tagPrefix": "schemas/platform/"
  },
  {
    "dir": "settings",
    "module": "github.com/acme/bo/settings",
    "tagPrefix": "settings/"
  }
]
`
	if code != exitOK || out != want {
		t.Errorf("exit %d\n%s%s", code, out, stderr)
	}
}

// A missing tag says so; a fetch that never reached the repository says
// that instead, so nobody goes looking for a tag that is there.
func TestFetchFailuresNameTheirCause(t *testing.T) {
	producerRepo(t)
	dir := consumer(t)
	if _, stderr, code := runIn(t, dir, "mod", "require", modPath, "v9.9.9"); code != exitUsage || !strings.Contains(stderr, "has no tag schemas/v9.9.9") {
		t.Errorf("missing tag: exit %d\n%s", code, stderr)
	}
	t.Setenv("GIT_CONFIG_VALUE_0", "https://github.com/acme/elsewhere.git") // the module's URL is no longer rewritten
	t.Setenv("GIT_CONFIG_COUNT", "3")
	t.Setenv("GIT_CONFIG_KEY_2", "url.file:///nonexistent/repo.insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_2", "https://github.com/acme/currency.git")
	if _, stderr, code := runIn(t, dir, "mod", "require", modPath, "v1.0.0"); code != exitUsage || !strings.Contains(stderr, "@v1.0.0: cannot fetch https://github.com/acme/currency.git") || strings.Contains(stderr, "no tag") {
		t.Errorf("unreachable: exit %d\n%s", code, stderr)
	}
}

// An unpublished file next to a published folder imports its sibling schema
// by the name an include root finds it under, as a consumer project's
// clients.prague does. The file is keyed by its module path; the import must
// still resolve to it, however the run names it. A relative import the roots
// do not reach says so, and names the module path.
func TestAnUnpublishedFileImportsAPublishedOneThroughARoot(t *testing.T) {
	root := t.TempDir()
	writeSchema(t, root, "prague.mod", "module github.com/acme/cm\n\nprague 1\n\npublish schemas\n")
	writeSchema(t, root, "schemas/currency-info.prague", "revision 1;\nnamespace Contracts;\ntable CurrencyInfo [topic(\"ci\")] { key uint16 number = 1; string code = 2; }\n")
	client := func(imp string) {
		writeSchema(t, root, "src/App/clients.prague", "revision 1;\nnamespace App;\nimport \""+imp+"\";\nview Slim of CurrencyInfo { number; }\nclient App { consume Slim; }\n")
	}
	client("currency-info.prague")
	for _, args := range [][]string{
		{"check", "-I", "schemas", "schemas/currency-info.prague", "src/App/clients.prague"},
		{"check", "-I", "schemas", "src/App/clients.prague"},
		{"check", "schemas/currency-info.prague", "src/App/clients.prague"},
	} {
		if _, stderr, code := runIn(t, root, args...); code != exitOK {
			t.Errorf("%v: exit %d\n%s", args, code, stderr)
		}
	}
	client("../../schemas/currency-info.prague")
	_, stderr, code := runIn(t, root, "check", "-I", "schemas", "src/App/clients.prague")
	if code == exitOK || !strings.Contains(stderr, `publishes it as "github.com/acme/cm/schemas/currency-info.prague"`) || strings.Contains(stderr, "remote module") {
		t.Errorf("exit %d, want PRAGUEC0107 naming the module path:\n%s", code, stderr)
	}
}
