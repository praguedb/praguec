package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
)

// cliEnv makes the test binary run as praguec: TestMain hands its arguments
// to run, so a test can start real, separate praguec processes.
const cliEnv = "PRAGUEC_TEST_AS_CLI"

func TestMain(m *testing.M) {
	if os.Getenv(cliEnv) == "1" {
		os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
	}
	os.Exit(m.Run())
}

// Several praguec processes on one cold module cache, as a parallel
// `dotnet build` starts them: each must exit 0 with the same output. They
// share the cache's bare repository, so without the repository lock their
// fetches collide on git's shallow file and lock files.
func TestConcurrentProcessesShareOneColdCache(t *testing.T) {
	producerRepo(t)
	const n = 8
	dirs := make([]string, n)
	for i := range dirs {
		dirs[i] = consumer(t)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		code   int
		stderr string
		files  map[string]string
	}
	results := make([]result, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out := filepath.Join(dirs[i], "gen")
			cmd := exec.Command(self, "generate", "-o", out, "caches")
			cmd.Dir = dirs[i]
			cmd.Env = append(os.Environ(), cliEnv+"=1")
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			<-start
			err := cmd.Run()
			r := result{stderr: stderr.String(), files: map[string]string{}}
			if ee, ok := err.(*exec.ExitError); ok {
				r.code = ee.ExitCode()
			} else if err != nil {
				r.code, r.stderr = -1, err.Error()
			}
			names, _ := os.ReadDir(out)
			for _, e := range names {
				b, _ := os.ReadFile(filepath.Join(out, e.Name()))
				r.files[e.Name()] = string(b)
			}
			results[i] = r
		}()
	}
	close(start)
	wg.Wait()

	for i, r := range results {
		if r.code != exitOK {
			t.Errorf("process %d: exit %d\n%s", i, r.code, r.stderr)
		}
	}
	if t.Failed() {
		return
	}
	want := results[0].files
	if len(want) == 0 {
		t.Fatal("generated nothing")
	}
	for i, r := range results[1:] {
		if !sameFiles(want, r.files) {
			t.Errorf("process %d generated %v, process 0 %v", i+1, keys(r.files), keys(want))
		}
	}
	// Every process locked the one commit, to the one hash.
	lock0, _ := os.ReadFile(filepath.Join(dirs[0], "prague.lock"))
	for i, d := range dirs[1:] {
		if lock, _ := os.ReadFile(filepath.Join(d, "prague.lock")); !bytes.Equal(lock, lock0) {
			t.Errorf("process %d locked:\n%s\nprocess 0:\n%s", i+1, lock, lock0)
		}
	}
	if !strings.Contains(string(lock0), modPath+" v1.0.0 ") {
		t.Errorf("prague.lock:\n%s", lock0)
	}
}

// Several processes in one directory write one prague.lock: each write is
// whole, so every process reads a lock it can parse.
func TestConcurrentProcessesShareOneDirectory(t *testing.T) {
	producerRepo(t)
	dir := consumer(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const n = 6
	var wg sync.WaitGroup
	errs := make([]string, n)
	start := make(chan struct{})
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(self, "check", "caches")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), cliEnv+"=1")
			<-start
			if out, err := cmd.CombinedOutput(); err != nil {
				errs[i] = err.Error() + "\n" + string(out)
			}
		}()
	}
	close(start)
	wg.Wait()
	for i, e := range errs {
		if e != "" {
			t.Errorf("process %d: %s", i, e)
		}
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "prague.lock.tmp-*")); len(m) > 0 {
		t.Errorf("temporary lock files left behind: %v", m)
	}
}

func sameFiles(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func keys(m map[string]string) []string {
	var k []string
	for name := range m {
		k = append(k, name)
	}
	sort.Strings(k)
	return k
}

// --help and -h succeed on every command and subcommand: a script asking for
// usage has not made a mistake.
func TestHelpExitsZeroEverywhere(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{
		{"--help"}, {"-h"}, {"help"},
		{"generate", "--help"}, {"check", "-h"}, {"affected", "--help"}, {"breaking", "--help"},
		{"mod", "--help"}, {"mod", "help"}, {"mod", "init", "--help"}, {"mod", "require", "-h"},
		{"mod", "versions", "--help"}, {"mod", "published", "--help"}, {"mod", "download", "--help"},
		{"mod", "release", "--help"}, {"mod", "release", "--tag", "-h"}, {"mod", "tidy", "--help"},
	} {
		var out, errb bytes.Buffer
		if code := run(args, &out, &errb); code != exitOK {
			t.Errorf("praguec %s: exit %d\n%s", strings.Join(args, " "), code, errb.String())
		}
		if out.Len()+errb.Len() == 0 {
			t.Errorf("praguec %s printed no usage", strings.Join(args, " "))
		}
	}
	var out, errb bytes.Buffer
	if code := run([]string{"generate", "--bogus"}, &out, &errb); code != exitUsage {
		t.Errorf("an unknown flag: exit %d, want %d", code, exitUsage)
	}
}
