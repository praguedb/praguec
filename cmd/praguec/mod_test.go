package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const modPath = "github.com/acme/currency/schemas"

// producerRepo is a git repository holding a schema module in schemas/,
// whose exchange-rate file imports its sibling by its short name, tagged with
// a prefixed tag. Git is told the module's https URL is this directory, so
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
	gitRun("add", "-A")
	gitRun("commit", "-q", "-m", "v1")
	gitRun("tag", "currency-manager-schemas/v1.0.0")
	return repo, gitRun
}

func consumer(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeSchema(t, dir, "prague.mod", "module github.com/acme/bo/caches\n\nprague 1\n\nrequire "+modPath+" currency-manager-schemas/v1.0.0\n")
	writeSchema(t, dir, "caches/bo.prague", `revision 1;
namespace Bo;
import "`+modPath+`/exchange-rate.prague";
import "`+modPath+`/currency-info.prague";
view ExchangeRate of Contracts.ExchangeRate { id; quote [index]; }
view CurrencyInfo of CurrencyInfo { number; name; }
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
	if !strings.Contains(string(lock), modPath+" currency-manager-schemas/v1.0.0 "+commit+" sha256:") {
		t.Errorf("prague.lock:\n%s", lock)
	}

	// The consumer's views and what they use, the Currency enum; not the
	// module's tables, which the views stand in for.
	out := filepath.Join(dir, "gen")
	if _, stderr, code := runIn(t, dir, "generate", "-o", out, "caches"); code != exitOK {
		t.Fatalf("generate: exit %d\n%s", code, stderr)
	}
	names, _ := os.ReadDir(out)
	var got []string
	for _, n := range names {
		got = append(got, n.Name())
	}
	if strings.Join(got, ",") != "Currency.cs,CurrencyInfo.cs,ExchangeRate.cs" {
		t.Errorf("generated %v", got)
	}
	// generate=none on the require: the consumer has Currency from a package.
	writeSchema(t, dir, "prague.mod", "prague 1\nrequire "+modPath+" currency-manager-schemas/v1.0.0 generate=none\n")
	none := filepath.Join(dir, "gen-none")
	if _, stderr, code := runIn(t, dir, "generate", "-o", none, "caches"); code != exitOK {
		t.Fatalf("generate: exit %d\n%s", code, stderr)
	}
	if names, _ := os.ReadDir(none); len(names) != 2 {
		t.Errorf("generate=none wrote %v", names)
	}
	cs, _ := os.ReadFile(filepath.Join(out, "ExchangeRate.cs"))
	if !strings.Contains(string(cs), "DataCacheForeignKey<global::Bo.CurrencyInfo>") || strings.Contains(string(cs), "DataCacheIndex") {
		t.Errorf("ExchangeRate.cs:\n%s", cs)
	}

	// A moved tag is not followed: the lock's commit is what builds, even
	// with the cache gone.
	writeSchema(t, filepath.Join(gitRun("rev-parse", "--show-toplevel")), "schemas/currency-info.prague", "revision 1;\nnamespace Contracts;\n")
	gitRun("commit", "-q", "-am", "breaks everything")
	gitRun("tag", "-f", "currency-manager-schemas/v1.0.0")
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
	if _, stderr, code := runIn(t, dir, "check", "caches"); code != exitDiags || !strings.Contains(stderr, modPath+"@currency-manager-schemas/v1.0.0/") {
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
	if _, stderr, code := runIn(t, dir, "mod", "require", modPath, "currency-manager-schemas/v1.0.0"); code != exitOK {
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
	writeSchema(t, dir, "prague.mod", "prague 1\n\nrequire "+modPath+" currency-manager-schemas/v1.0.0\n\nreplace "+modPath+" => "+filepath.ToSlash(filepath.Join(repo, "schemas"))+"\n")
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
	writeSchema(t, dir, "prague.mod", "prague 1\n\nrequire "+modPath+" currency-manager-schemas/v1.0.0\n")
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

// One run is one module: inputs under two prague.mods are refused, rather
// than the second resolving against the first's requires.
func TestInputsOfTwoModulesAreRefused(t *testing.T) {
	producerRepo(t)
	dir := consumer(t)
	writeSchema(t, dir, "platform/prague.mod", "module github.com/acme/bo/platform\n\nprague 1\n")
	writeSchema(t, dir, "platform/p.prague", "revision 1;\nnamespace P;\nrecord R { string a = 1; }\n")
	_, stderr, code := runIn(t, dir, "check", "caches", "platform")
	if code != exitUsage || !strings.Contains(stderr, "belong to two modules") {
		t.Errorf("exit %d\n%s", code, stderr)
	}
}

// A workspace: a root prague.mod that `use`s a published module and a plain
// directory of views, one graph and one lock at the root, imports of the used
// module's path read locally, and each run generating exactly its files.
func TestAWorkspaceResolvesItsModulesLocally(t *testing.T) {
	producerRepo(t)
	root := t.TempDir()
	writeSchema(t, root, "prague.mod", "prague 1\n\nuse (\n\t./schemas/platform\n\t./funds\n)\n\nrequire "+modPath+" currency-manager-schemas/v1.0.0\n")
	writeSchema(t, root, "schemas/platform/prague.mod", "module github.com/acme/bo/schemas/platform\n\nprague 1\n\nrequire "+modPath+" currency-manager-schemas/v1.0.0\n")
	writeSchema(t, root, "schemas/platform/kind.prague", "revision 1;\nnamespace Platform;\nenum Kind { UNKNOWN = 0; B2B = 1; }\n")
	writeSchema(t, root, "schemas/platform/operator.prague", `revision 1;
namespace Platform;
import "kind.prague";
table OperatorInfo { key int64 id = 1; string name = 2; Kind kind = 3; }
`)
	writeSchema(t, root, "funds/funds.prague", `revision 1;
namespace Funds;
import "`+modPath+`/currency-info.prague";
import "`+modPath+`/exchange-rate.prague";
import "github.com/acme/bo/schemas/platform/operator.prague";
view CurrencyInfo of Contracts.CurrencyInfo { number; name; }
view ExchangeRate of Contracts.ExchangeRate { id; quote; }
view OperatorInfo of Platform.OperatorInfo { id; kind; }
`)

	// Inputs from both used modules in one run, the platform file reached
	// both by name and by its module path: one file, no duplicate.
	if _, stderr, code := runIn(t, root, "check", "funds", "schemas/platform"); code != exitOK {
		t.Fatalf("check: exit %d\n%s", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "schemas/platform/prague.lock")); err == nil {
		t.Error("a used module got a lock of its own")
	}
	lock, _ := os.ReadFile(filepath.Join(root, "prague.lock"))
	if !strings.Contains(string(lock), modPath+" ") || strings.Contains(string(lock), "acme/bo") {
		t.Errorf("root lock:\n%s", lock)
	}

	gen := func(args ...string) []string {
		t.Helper()
		out := t.TempDir()
		if _, stderr, code := runIn(t, root, append([]string{"generate", "-o", out}, args...)...); code != exitOK {
			t.Fatalf("generate %v: exit %d\n%s", args, code, stderr)
		}
		entries, _ := os.ReadDir(out)
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		return names
	}
	// Only the files given: not Currency (remote), not Kind (another file of
	// the platform module), not the platform's table.
	if got := strings.Join(gen("funds"), ","); got != "CurrencyInfo.cs,ExchangeRate.cs,OperatorInfo.cs" {
		t.Errorf("generate funds: %s", got)
	}
	if got := strings.Join(gen("schemas/platform/operator.prague"), ","); got != "OperatorInfo.cs" {
		t.Errorf("generate operator: %s", got)
	}
	// The opt-in for a remote module without a package.
	writeSchema(t, root, "prague.mod", "prague 1\n\nuse (\n\t./schemas/platform\n\t./funds\n)\n\nrequire "+modPath+" currency-manager-schemas/v1.0.0 generate=used\n")
	if got := strings.Join(gen("funds"), ","); got != "Currency.cs,CurrencyInfo.cs,ExchangeRate.cs,OperatorInfo.cs" {
		t.Errorf("generate=used: %s", got)
	}
	// mod download from inside a used module resolves the workspace's graph.
	if _, stderr, code := runIn(t, filepath.Join(root, "schemas/platform"), "mod", "download"); code != exitOK {
		t.Errorf("mod download in a used module: exit %d\n%s", code, stderr)
	}
}
