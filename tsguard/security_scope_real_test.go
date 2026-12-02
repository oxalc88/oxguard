package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

// scanWithRealEngine runs the pinned engine with the production scope arguments for root
// and returns the files it reports findings for (slash separated, sorted).
func scanWithRealEngine(t *testing.T, engine, root string, excludeTests bool) []string {
	t.Helper()
	scan, err := securityScanArgs(root, defaultExcludes, excludeTests)
	if err != nil || scan.empty {
		t.Fatalf("scope: %+v, %v", scan, err)
	}
	args := append([]string{"scan", "--config", filepath.Join("node_modules", ".cache", "oxguard", "rules"), "--json", "--quiet"}, scan.args...)
	cmd := exec.Command(engine, args...) //nolint:gosec
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "OPENGREP_ENABLE_VERSION_CHECK=false")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("engine failed: %v\n%s", err, out)
	}
	var report struct {
		Results []struct {
			Path string `json:"path"`
		} `json:"results"`
		Errors []json.RawMessage `json:"errors"`
	}
	if err := json.Unmarshal(out, &report); err != nil || len(report.Errors) != 0 {
		t.Fatalf("bad engine report: %v %v\n%s", err, report.Errors, out)
	}
	var files []string
	for _, result := range report.Results {
		files = append(files, filepath.ToSlash(result.Path))
	}
	sort.Strings(files)
	return files
}

// realScopeShim verifies the explicit test setting against the pinned engine.
func realScopeShim(t *testing.T, engine string) {
	for _, c := range []struct {
		name                                    string
		excludeTests, scanFile, gitFile, notice bool
		want                                    []string
	}{
		{"default with project ignore", true, true, true, false, nil},
		{"false with empty Git-root ignore", false, false, true, false, []string{"src/tests/t.ts", "tests/t.ts"}},
		{"false with subproject ignore only", false, true, false, true, []string{"tests/t.ts"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			top := t.TempDir()
			gitInit(t, top)
			app := filepath.Join(top, "packages", "app")
			write := func(path, content string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			for _, file := range []string{"tests/t.ts", "src/tests/t.ts", "vendor/v.ts"} {
				write(filepath.Join(app, file), "eval('x');\n")
			}
			write(filepath.Join(app, "src/a.ts"), "export const ok = 1;\n")
			write(filepath.Join(app, "node_modules/.cache/oxguard/rules/rule.yaml"), "rules:\n  - id: eval-use\n    languages: [typescript, javascript]\n    message: eval\n    severity: ERROR\n    pattern: eval($X)\n")
			if c.scanFile {
				write(filepath.Join(app, ".semgrepignore"), "docs/\n")
			}
			if c.gitFile {
				write(filepath.Join(top, ".semgrepignore"), "")
			}
			scan, err := securityScanArgs(app, defaultExcludes, c.excludeTests)
			if err != nil || (scan.notice != "") != c.notice {
				t.Fatalf("scope %+v: %v", scan, err)
			}
			got := scanWithRealEngine(t, engine, app, c.excludeTests)
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("files = %v, want %v", got, c.want)
			}
		})
	}
}

func TestSecurityScopePinnedEngine(t *testing.T) {
	engine := os.Getenv("OXGUARD_SCOPE_TEST_ENGINE")
	if engine == "" {
		t.Skip("set OXGUARD_SCOPE_TEST_ENGINE to the pinned engine")
	}
	realScopeShim(t, engine)
}
