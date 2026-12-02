package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/oxalc88/oxguard/contract"
)

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required for this test")
	}
}

func gitInit(t *testing.T, dir string) {
	t.Helper()
	requireGit(t)
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
}

func excludesOf(args []string) []string {
	var patterns []string
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--exclude" {
			patterns = append(patterns, args[i+1])
		}
	}
	return patterns
}

func contains(list []string, item string) bool {
	for _, value := range list {
		if value == item {
			return true
		}
	}
	return false
}

// The two layers are a fixed, partitioned copy of Opengrep 1.23.0's template;
// together they must reproduce it entry for entry.
func TestSecurityDefaultLayersAreTheV123Template(t *testing.T) {
	template := []string{".git", ".svn", ".hg", "_darcs", "CVS", "build/", "vendor/", "dist/", "*.min.js", ".env/", ".tox/",
		"node_modules/", ".npm/", ".yarn/", ".venv/", "_opam/", "_build/", "_cargo/", "test/", "tests/", "testsuite/", "*_test.go"}
	got := append(append([]string{}, securityBaselineExcludes...), securityReplaceableDefaults...)
	if !reflect.DeepEqual(got, template) {
		t.Fatalf("default layers drifted from the v1.23.0 template: %q", got)
	}
	if !reflect.DeepEqual(securityReplaceableDefaults, []string{"test/", "tests/", "testsuite/", "*_test.go"}) {
		t.Fatalf("only the conventional test paths may be project-replaceable: %q", securityReplaceableDefaults)
	}
}

// The mapping reproduces main's 1.23.0 behavior: leading and trailing slashes
// never anchored anything (scripts/compare-opengrep.py proves it per form).
func TestOpengrepExcludePattern(t *testing.T) {
	cases := map[string]string{
		"node_modules":  "**/node_modules",
		"dist":          "**/dist",
		"cache/private": "**/cache/private",
		"/src":          "**/src",
		"src/":          "**/src",
		"/src/":         "**/src",
		"//src":         "**/src",
		"a/b":           "**/a/b",
		"/a/b":          "**/a/b",
		"/a/b/":         "**/a/b",
		"/a.ts":         "**/a.ts",
		"*.snap":        "**/*.snap",
		"/*.ts":         "**/*.ts",
		"**/generated":  "**/generated",
		"x/**":          "**/x/**",
		"./dist":        "**/./dist",
		"!keep":         "**/!keep",
		"#note":         "**/#note",
		"/a b/ü":        "**/a b/ü",
		"a//b":          "**/a/b",
		"/a//b/":        "**/a/b",
		"a///b":         "**/a/b",
		"a//b//":        "**/a/b",
		"//a//b":        "**/a/b",
		"a/./b":         "**/a/./b",
	}
	for entry, want := range cases {
		got, err := opengrepExcludePattern(entry)
		if err != nil || got != want {
			t.Errorf("%q = %q, %v; want %q", entry, got, err, want)
		}
	}
	// 1.23.0 excluded every file for these; silently disabling the gate is rejected.
	for _, entry := range []string{"", "/", "//"} {
		if got, err := opengrepExcludePattern(entry); err == nil {
			t.Errorf("%q accepted as %q", entry, got)
		}
	}
	if runtime.GOOS == "windows" {
		if got, _ := opengrepExcludePattern(`\src\gen`); got != "**/src/gen" {
			t.Errorf("windows separators not normalized: %q", got)
		}
	}
}

func TestSecurityScopeOutsideGitPinsProjectAndAddsDefaults(t *testing.T) {
	root := t.TempDir()
	scope, err := securityScopeArgs(root, []string{"dist", "/src"}, true)
	if err != nil {
		t.Fatal(err)
	}
	args := scope.args
	if !reflect.DeepEqual(args[:2], []string{"--project-root", "."}) {
		t.Fatalf("non-git scan must pin the project root first: %q", args)
	}
	if contains(args, "--force-exclude") {
		t.Fatalf("--force-exclude would drop root files named like directory entries: %q", args)
	}
	excludes := excludesOf(args)
	for _, want := range []string{"**/dist", "**/src", "tests/", "vendor/", "*.min.js", "build/", "test/", "node_modules/"} {
		if !contains(excludes, want) {
			t.Errorf("missing exclude %q in %q", want, excludes)
		}
	}
}

func scopeOf(t *testing.T, root string, excludes []string) securityScope {
	t.Helper()
	scope, err := securityScopeArgs(root, excludes, true)
	if err != nil {
		t.Fatal(err)
	}
	return scope
}

func TestSecurityScopeInGitKeepsNativeProject(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	scope := scopeOf(t, root, []string{"/src"})
	if contains(scope.args, "--project-root") {
		t.Fatalf("Git projects keep Opengrep's native Git root and .gitignore handling: %q", scope.args)
	}
	// The same mapping everywhere: no anchoring and no Git-relative translation.
	if !contains(excludesOf(scope.args), "**/src") || !contains(excludesOf(scope.args), "tests/") {
		t.Fatalf("unexpected excludes %q", excludesOf(scope.args))
	}
	sub := filepath.Join(root, "packages", "app")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	subScope := scopeOf(t, sub, []string{"/src"})
	if !reflect.DeepEqual(excludesOf(subScope.args), excludesOf(scope.args)) || contains(subScope.args, "--project-root") {
		t.Fatalf("subproject scope = %q", subScope.args)
	}
}

// Config alone controls test arguments; only the engine project root controls the notice.
func TestSecurityScopeTestConfigAndIgnoreLocations(t *testing.T) {
	for _, inGit := range []bool{false, true} {
		for _, location := range []string{"none", "scan", "git", "nested"} {
			for _, excludeTests := range []bool{false, true} {
				t.Run(fmt.Sprintf("git=%v/%s/exclude=%v", inGit, location, excludeTests), func(t *testing.T) {
					top := t.TempDir()
					root := top
					if inGit {
						gitInit(t, top)
						root = filepath.Join(top, "app")
					}
					if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
						t.Fatal(err)
					}
					dir := map[string]string{"scan": root, "git": top, "nested": filepath.Join(root, "src")}[location]
					if dir != "" {
						if err := os.WriteFile(filepath.Join(dir, ".semgrepignore"), nil, 0o644); err != nil {
							t.Fatal(err)
						}
					}
					scope, err := securityScopeArgs(root, []string{"dist"}, excludeTests)
					if err != nil {
						t.Fatal(err)
					}
					want := append([]string{"**/dist"}, securityBaselineExcludes...)
					if excludeTests {
						want = append(want, securityReplaceableDefaults...)
					}
					if !reflect.DeepEqual(excludesOf(scope.args), want) {
						t.Fatalf("args = %q, want %q", excludesOf(scope.args), want)
					}
					projectFile := location == "git" || (!inGit && location == "scan")
					wantNotice := !excludeTests && !projectFile
					if (scope.notice != "") != wantNotice {
						t.Fatalf("notice %q, want present %v", scope.notice, wantNotice)
					}
					noticeRoot := top
					if inGit {
						var err error
						noticeRoot, err = filepath.EvalSymlinks(top)
						if err != nil {
							t.Fatal(err)
						}
					}
					if wantNotice && !strings.Contains(scope.notice, filepath.Join(noticeRoot, ".semgrepignore")) {
						t.Fatalf("wrong notice root: %q", scope.notice)
					}
					if contains(scope.args, "--project-root") == inGit {
						t.Fatalf("wrong project flags: %q", scope.args)
					}
				})
			}
		}
	}
}

// A Git root whose directory name ends in CR or LF must be found as is: trimming
// those characters would miss the Git-root .semgrepignore and emit a false notice.
func TestSecurityScopeGitRootNameEndingInLineBreak(t *testing.T) {
	requireGit(t)
	if runtime.GOOS == "windows" {
		t.Skip("Windows file names cannot contain CR or LF")
	}
	for _, suffix := range []string{"\r", "\n", "\r\n"} {
		top := filepath.Join(t.TempDir(), "repo"+suffix)
		sub := filepath.Join(top, "packages", "app")
		if err := os.MkdirAll(sub, 0o755); err != nil {
			t.Fatal(err)
		}
		gitInit(t, top)
		if err := os.WriteFile(filepath.Join(top, ".semgrepignore"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		// Git reports the symlink-resolved path (macOS temp dirs live under the
		// /var -> /private/var symlink).
		want, err := filepath.EvalSymlinks(top)
		if err != nil {
			t.Fatal(err)
		}
		project, inGit := detectGitProject(sub)
		if !inGit || project.top != want {
			t.Fatalf("suffix %q: Git root = %q (in Git %v), want %q", suffix, project.top, inGit, want)
		}
		if scope, _ := securityScopeArgs(sub, nil, false); scope.notice != "" {
			t.Errorf("suffix %q: Git-root .semgrepignore ignored, false notice: %q", suffix, scope.notice)
		}
	}
}

// When the scan root is the Git root nothing changes: one file, one location,
// and the root file is the project file.
func TestSecurityScopeScanRootEqualToGitRoot(t *testing.T) {
	top := t.TempDir()
	gitInit(t, top)
	if !contains(excludesOf(scopeOf(t, top, nil).args), "tests/") {
		t.Fatal("defaults missing at the Git root")
	}
	if err := os.WriteFile(filepath.Join(top, ".semgrepignore"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	scope := scopeOf(t, top, nil)
	if !contains(excludesOf(scope.args), "tests/") || !contains(excludesOf(scope.args), "vendor/") {
		t.Fatalf("root file must not replace test defaults or the baseline: %q", excludesOf(scope.args))
	}
}

func TestSecurityScopeRejectsInvalidExclusions(t *testing.T) {
	for _, entry := range []string{"", "/"} {
		_, err := securityScopeArgs(t.TempDir(), []string{entry}, true)
		var config *scopeConfigError
		if !errors.As(err, &config) {
			t.Fatalf("%q: want a configuration error, got %v", entry, err)
		}
	}
}

// Target selection is read-only: it neither creates files nor needs a writable
// scan root, unlike the removed snapshot, and leaves no temporary files behind.
func TestSecurityScanArgsWriteNothingIntoProject(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"src", "tests"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	list := func() []string {
		var names []string
		_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			names = append(names, path)
			return nil
		})
		return names
	}
	before := list()
	if os.Geteuid() != 0 {
		if err := os.Chmod(root, 0o555); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(root, 0o755)
	}
	scan, err := securityScanArgs(root, defaultExcludes, true)
	if err != nil {
		t.Fatal(err)
	}
	if after := list(); !reflect.DeepEqual(before, after) {
		t.Fatalf("scope selection changed the project: %v -> %v", before, after)
	}
	if !contains(scan.args, "."+string(os.PathSeparator)+"src") {
		t.Fatalf("root targets missing: %q", scan.args)
	}
}

func TestSecurityScanArgsKeepRootTargetsAndNeverEnumerateDependencies(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"src", "node_modules", ".git", "--option"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	scan, err := securityScanArgs(root, defaultExcludes, true)
	if err != nil {
		t.Fatal(err)
	}
	args := scan.args
	prefix := "." + string(os.PathSeparator)
	if tail := args[len(args)-2:]; !reflect.DeepEqual(tail, []string{prefix + "--option", prefix + "src"}) {
		t.Fatalf("targets = %q", tail)
	}
	joined := strings.Join(args, "\x00")
	if strings.Contains(joined, "\x00"+prefix+"node_modules") || strings.Contains(joined, "\x00"+prefix+".git") {
		t.Fatalf("dependency or VCS directory used as target: %q", args)
	}
}

// Only minified root files: nothing to scan, and Opengrep must not be started.
func TestSecurityScanArgsEmptySelectionIsExplicit(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "x.min.js"), []byte("eval('x')"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	scan, err := securityScanArgs(root, defaultExcludes, true)
	if err != nil || !scan.empty || len(scan.args) != 0 {
		t.Fatalf("scan = %+v, err = %v; want an explicit empty selection", scan, err)
	}
	// A project with no root entries at all keeps its configuration error.
	if _, err := securityScanArgs(t.TempDir(), defaultExcludes, true); err == nil {
		t.Fatal("a root with no files must still be reported")
	}
}

func TestRecordEmptySecurityScanIsCleanAndComplete(t *testing.T) {
	result := newRunResult("check")
	r := &Runner{outputMode: "json", result: result}
	if code := r.recordEmptySecurityScan(); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if err := result.Finish(0); err != nil {
		t.Fatal(err)
	}
	if len(result.Findings) != 0 || result.Status != StatusPass || result.Assessment != Complete {
		t.Fatalf("empty scan result = status %q assessment %q findings %d", result.Status, result.Assessment, len(result.Findings))
	}
	if len(result.Gates) != 1 || result.Gates[0].Name != "security" || result.Gates[0].Status != StatusPassed {
		t.Fatalf("gates = %+v", result.Gates)
	}
}

// Used by scripts/compare-opengrep.py so the engine comparison runs the
// production argument construction.
func TestSecurityScopeComparisonHelper(t *testing.T) {
	root := os.Getenv("OXGUARD_COMPARE_ROOT")
	if root == "" {
		t.Skip("comparison harness only")
	}
	excludes := append([]string{}, defaultExcludes...)
	if extra := os.Getenv("OXGUARD_COMPARE_EXCLUDE"); extra != "" {
		var more []string
		if err := json.Unmarshal([]byte(extra), &more); err != nil {
			t.Fatal(err)
		}
		excludes = append(excludes, more...)
	}
	scan, err := securityScanArgs(root, excludes, os.Getenv("OXGUARD_COMPARE_INCLUDE_TESTS") != "1")
	result := map[string]any{"args": scan.args, "empty": scan.empty,
		"layers": map[string]any{"baseline": securityBaselineExcludes, "replaceable": securityReplaceableDefaults}}
	if err != nil {
		// A rejected configuration or a fail-closed scope is part of the measured behavior, not a test failure.
		result["error"] = err.Error()
	}
	data, _ := json.Marshal(result)
	if err := os.WriteFile(os.Getenv("OXGUARD_COMPARE_ARGS"), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSecurityExcludeTestsConfig(t *testing.T) {
	for _, c := range []struct {
		content string
		want    bool
	}{
		{"", true}, {"security-exclude-tests = true", true}, {"security-exclude-tests = false", false},
	} {
		root := t.TempDir()
		if c.content != "" {
			if err := os.WriteFile(filepath.Join(root, "oxguard.toml"), []byte(c.content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		cfg, err := buildConfig(config{output: "json"}, root)
		if err != nil || cfg.securityExcludeTests != c.want {
			t.Fatalf("%q: config=%+v, err=%v", c.content, cfg, err)
		}
	}
	for _, mode := range []string{"agent", "json", "human"} {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "oxguard.toml"), []byte(`security-exclude-tests = "false"`), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := buildConfig(config{output: mode}, root)
		if mode == "human" {
			if err != nil || !cfg.securityExcludeTests {
				t.Fatalf("human fallback: %+v, %v", cfg, err)
			}
		} else if err == nil {
			t.Fatalf("%s accepted a non-boolean value", mode)
		}
	}
}

func TestSecurityScopeNoticeIsNeutralAndOncePerRun(t *testing.T) {
	scope, err := securityScopeArgs(t.TempDir(), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"human", "agent", "json"} {
		t.Run(mode, func(t *testing.T) {
			result := newRunResult("security")
			result.RecordGate("security", true, true)
			if err := result.Finish(0); err != nil {
				t.Fatal(err)
			}
			before, _ := json.Marshal(result)
			r := &Runner{outputMode: mode, result: result}
			read, write, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			old := os.Stdout
			os.Stdout = write
			defer func() { os.Stdout = old }()
			r.recordSecurityNotice(scope.notice)
			r.recordSecurityNotice(scope.notice)
			os.Stdout = old
			write.Close()
			human, err := io.ReadAll(read)
			read.Close()
			if err != nil {
				t.Fatal(err)
			}
			if err := result.Finish(0); err != nil {
				t.Fatal(err)
			}
			if len(result.Notices) != 1 {
				t.Fatalf("notices: %v", result.Notices)
			}
			var out bytes.Buffer
			if mode == "human" {
				out.Write(human)
			} else {
				if len(human) != 0 {
					t.Fatalf("machine output leaked human text: %s", human)
				}
				if err := reportResult(&out, mode, result); err != nil {
					t.Fatal(err)
				}
			}
			if strings.Count(out.String(), "Opengrep still skips nested test paths") != 1 {
				t.Fatalf("notice output: %s", out.String())
			}
			result.Notices = nil
			after, _ := json.Marshal(result)
			if !bytes.Equal(before, after) {
				t.Fatalf("notice changed outcome: %s -> %s", before, after)
			}
		})
	}
}

func TestSecurityScopeUnreadableIgnoreFileEmitsNotice(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires Unix file permissions and a non-root user")
	}
	root := t.TempDir()
	path := filepath.Join(root, ".semgrepignore")
	if err := os.WriteFile(path, nil, 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(path, 0o600)
	scope, err := securityScopeArgs(root, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if scope.notice == "" || !strings.Contains(scope.notice, path) {
		t.Fatalf("unreadable ignore file suppressed notice: %+v", scope)
	}
}

func TestSecurityScopeDiagnoseRetainsNoticeInFinalOutput(t *testing.T) {
	scope, err := securityScopeArgs(t.TempDir(), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if scope.notice == "" {
		t.Fatal("missing scope notice")
	}
	result := newRunResult("diagnose")
	result.PlanAnalyses(contract.Analysis{Name: "security", Gate: "security"}, contract.Analysis{Name: "security-again", Gate: "security"})
	for i := range result.Analyses {
		if code := result.CollectAnalysis(i, func(child *RunResult) int {
			analysis := &Runner{outputMode: "json", result: child}
			analysis.recordSecurityNotice(scope.notice)
			child.RecordGate("security", true, true)
			return 0
		}); code != 0 {
			t.Fatalf("collection exit = %d", code)
		}
	}
	if err := result.Finish(0); err != nil {
		t.Fatal(err)
	}
	if len(result.Notices) != 1 || result.Status != StatusPass || result.Assessment != Complete || len(result.Findings) != 0 || result.ExitCode != 0 {
		t.Fatalf("notice lost, duplicated or changed outcome: %+v", result)
	}
	for _, mode := range []string{"human", "agent", "json"} {
		var output bytes.Buffer
		if err := reportResult(&output, mode, result); err != nil {
			t.Fatal(err)
		}
		if strings.Count(output.String(), "Opengrep still skips nested test paths") != 1 {
			t.Fatalf("%s final output: %s", mode, output.String())
		}
		if mode == "json" {
			var decoded RunResult
			if err := json.Unmarshal(output.Bytes(), &decoded); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(decoded.Notices, []string{scope.notice}) {
				t.Fatalf("JSON notice: %v", decoded.Notices)
			}
		}
	}
}
