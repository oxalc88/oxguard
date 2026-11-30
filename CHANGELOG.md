# Changelog

All notable changes to oxguard are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Changed

- Upgrade the pinned Opengrep SAST engine from 1.23.0 to 2.1.0 without changing rule sources, blocking policy or enabling interfile analysis. Linux glibc/musl now share statically linked assets; Windows ships the verified upstream ZIP executable plus six individually pinned runtime DLLs. Engines grow to 162–176 MB (Windows executable 205 MB, 44 MB download); allow more package/cache disk space. npm and standalone execution verify all required engine files. See [comparison and compatibility evidence](docs/opengrep-2.1-migration.md).

### Compatibility and behavior changes in the security scan (Opengrep 2.1.0)

- `.semgrepignore` remains supported and now follows Opengrep 2.1.0 ignore semantics (gitignore-like). OxGuard neither parses nor writes ignore files. Users of a project `.semgrepignore` may notice: nested `.semgrepignore` files are now honored (a `src/.semgrepignore` listing `a.ts` now hides `src/a.ts`; 1.23.0 read only the scan directory's file); `!` negation and `[a-z]` character ranges are honored instead of silently dropped; `*` no longer crosses `/` (`src/*.ts` no longer hides `src/deep/c.ts`); inline ` # comment` suffixes are no longer stripped, so `docs/ # note` stops matching `docs/`; in a Git work tree a `.semgrepignore` at the Git root is now honored as well, and its patterns apply together with the scan directory's (1.23.0 read only the scan directory's); an unknown `:` directive is ignored instead of aborting the scan. Results for projects without a `.semgrepignore`, the security eval fixtures and `:include` of a file are identical to 1.23.0.
- Default scope is preserved. When the project has no `.semgrepignore`, the scan covers what 1.23.0 covered. OxGuard supplies 1.23.0's default ignore list as `--exclude` patterns in two layers: a baseline that always applies (version-control metadata, `build/`, `vendor/`, `dist/`, `*.min.js`, `.env/`, `.tox/`, package-manager and virtualenv directories) and the conventional test paths (`test/`, `tests/`, `testsuite/`, `*_test.go`), which a `.semgrepignore` at the scan root or the Git root still replaces. A project file can only add exclusions on top of the baseline; as a consequence, a project with a `.semgrepignore` no longer has vendored or build-output files scanned (1.23.0 scanned them once any project file existed).
- **Owner-approved scope reduction:** minified files (`*.min.js`) are never scanned, root-level files included; 1.23.0 scanned an explicit root `x.min.js` (a project whose only finding is in such a file now passes, and a project with only minified root files gets a clean, complete result without starting Opengrep). Other root-level files are scanned exactly as before, including files named like directory entries (`build`, `skills`, `CVS`).
- Git monorepos: a `.semgrepignore` in the scan directory (for example `packages/app`) or at the Git root replaces the test defaults for the root entries, as in 1.23.0 (a root-level `tests/` is scanned). Known limit, deferred by owner decision to a follow-up (branch `feat/opengrep-nested-test-restoration`): when the only `.semgrepignore` is at the scan root of a Git subproject, Opengrep 2.1.0's built-in test paths still skip nested test directories such as `src/tests` and directories named `*_test.go`, and nested `*_test.go` files, which 1.23.0 scanned. Workaround: add an empty `.semgrepignore` at the Git root. `.gitignore` keeps being honored from the Git root.
- Owner-approved expansion: in a Git work tree 1.23.0 skipped any path containing a carriage return (outside Git both engines scanned it); 2.1.0 scans it (a vulnerable `src/cr<CR>/a.ts` goes from exit 0 to exit 1). Unreadable directories: only an unreadable top-level root entry fails the scan when it is not excluded; an unreadable directory below a root entry is skipped silently by both engines, as before.
- tsguard `--exclude` and `oxguard.toml` `exclude` semantics are unchanged from the shipped version: every entry matches at any depth, slashes never anchored anything (`/src` excludes `src` and `lib/src`) and repeated slashes collapse (`a//b` means `a/b`), and root-level files cannot be excluded. Owner-approved reduction: because slashes now collapse everywhere, an entry with a double slash after a wildcard such as `**//src` excludes `src` at any depth; under 1.23.0 it matched nothing. Owner-approved hardening: an `oxguard.toml` entry that is empty or only slashes (`""`, `/`, `//`) is now rejected with an actionable invalid-configuration error. Under 1.23.0 such an entry excluded every file below the root entries (explicit root-level files stayed scanned), silently disabling the gate. The `--exclude` flag already rejected an empty element (`--exclude foo,` fails with `empty directory in --exclude`) and still does.
- Owner-approved difference: an unreadable directory that is excluded no longer aborts the scan (1.23.0 refused to start with exit 2); an unreadable top-level root entry that is not excluded still fails the scan (Opengrep reports a scan error); an unreadable directory below a root entry is skipped silently by both engines, as before. OxGuard writes no file into the scanned project.

- Refreshed the PyGuard skill and maintainability docs for structure, explicit-baseline change comparisons and complexity context. Readiness means the complete supported Python scope with deferred capabilities excluded, not full Tsguard parity; cognitive complexity stays advisory above 20. The Python agent trace was re-recorded from scratch against this skill revision; the previous trace is kept in evals/agent-traces/history/python-before-skill-docs.json. (#23 P9 PR 4; D4a, D6a)

### Added

- Python agent capture adds opt-in structure and explicit-baseline change scenarios, artifact-backed scoring, incomplete-result interpretation and deferred duplication reporting. New recordings retain their actual CLI version; existing traces remain compatible.

- Python maintainability parity CI now uses strict readiness: supplied evidence must cover every declared case for every supported implemented capability and all cases must pass. Deferred `quality.compiler_unsafe_operations`, `quality.discarded_failures` and P8 `change.native_duplication` count neither as pass nor failure and are listed explicitly. `pyguard_maintainability_ready` means complete supported Python scope with deferred items excluded, not full Tsguard parity; default mode continues to report planned capabilities without treating them as ready. (#23 P9 PR 2)

- PyGuard P9 PR 1 implements `quality.complexity_context`: structured radon runs retain per-function AST nesting measurements and a cached maintainability graph even on blocking complexity findings, without changing exit codes or blocking policy. Positive, negative and function-boundary evals cover it; Python compiler-unsafe-operation and discarded-failure capabilities are explicitly deferred with follow-up text, never counted as passing. (#23)

- PyGuard P7b adds per-function Radon cyclomatic and complexipy cognitive baseline/candidate scores, cognitive totals, matched deltas and advisory `FUNCTION_COMPLEXITY_INCREASE` warnings with related baseline locations. Matching uses unique file/qualname, then unique exact token fingerprints; ambiguous copies remain unmatched. File matching also recognizes unique exact source hashes. Native complexipy suppressions (`# noqa: complexipy`, `# complexipy: ignore`) and failures leave unknown scores and partial change (exit 1), while foreign noqa/type-ignore comments remain complete. Candidate policy still applies to both sides and `check --baseline` remains advisory. The v1 `.pyguard-cache/maintainability-change.json` artifact records both profiles, policy, matches and structure; Python uses exact nullable cognitive scores and independently measures closures while parents retain native folding. Seven Git-fixture evals implement `change.function_complexity` and `change.truthful_completeness`; P8 duplication remains deferred. (#23)


- PyGuard P7a adds `change --baseline <ref>` with bounded inert Git regular-blob materialization and candidate scope/config/test exclusions on both sides. It reuses the `.py` structure pipeline and candidate-installed Radon for graph/wrapper/branch aggregates, file CC/MI/Halstead metrics, totals/minimum MI and path-identical CC/MI deltas; `.pyi` blobs are retained but not measured. Complexity-displacement, new-cycle and coupling-increase findings are advisory. Focused change exits 1 when not evaluated/incomplete; `check --baseline` adds advisory evidence without changing its blocking outcome or exit code. No baseline code/config executes. The displacement and false-positive-control capabilities have Git-fixture coverage; P7b extends them below. (#23)

- PyGuard `structure` reports advisory `SILENT_EXCEPTION_FALLBACK`, `SILENT_EXCEPTION_EXIT` and `REPEATED_ERROR_HANDLER` findings for in-scope non-test Python handlers. Findings use fixed thresholds, preserve the exit code, and are available through `structure`, `audit` and `diagnose`; Python fallback/exit rules apply only to broad handlers and exclude `pass` (covered by Ruff S110). Repeated-handler fingerprints tokenize handler bodies only and preserve identifiers and literals. (#23)

**Upgrade note:** PyGuard cognitive complexity stays advisory: a function scoring above 20 reports the warning `pyguard.complexipy.cognitive_exceeded` but never blocks or changes the exit code or the gate/overall pass–fail outcome. Exactly 20 is clean. Review the reported control flow and required behavior before deciding whether to refactor.

**Upgrade note:** For projects with no Ruff configuration, PyGuard now enables blocking Ruff rules S110 (try-except-pass) and B012 (jump in finally). A `pass`-only handler on a bare `except:` or on `except Exception:`/`except BaseException:`, or a control-flow statement in `finally`, therefore fails the ruff gate and `pyguard check`. Ruff's default `check-typed-exception = false` leaves typed handlers such as `except ValueError: pass` unflagged. Projects with a `[tool.ruff]`/`[tool.ruff.*]` table, `ruff.toml`, or `.ruff.toml` are unaffected: their Ruff configuration remains authoritative, including any `ignore` entries.

### Added

- PyGuard measures advisory Python delegation smells in `pyguard structure` (#23 P6). Module-level, undecorated `def`/`async def` functions with plain positional-or-keyword parameters and exactly one `return <Call>` (an optional leading docstring is allowed) forward only when the call target is a bare `Name` resolved by pyan3 to exactly one in-scope function other than itself, the arguments are the parameters as bare names in the same order without keywords or starred arguments, and the textual `ast.unparse` return annotations match (both absent or equal). An `async def` forwards only as `return await b(...)` to another `async def` (`async-return-await`); a plain `def` returning a call is `sync`, and an un-awaited async return, awaiting a non-async target, methods, nested functions, decorated functions, parameter defaults/`*args`/`**kwargs`/keyword-only/positional-only parameters and transformed or reordered arguments never forward. Every function gets `delegation.depth` (`layers`, with a forwarding cycle reported as 0), and every forwarding function gets `delegation.forwarding` (value 1, `calls`) with additive measurement `forwarding_mode` and module-qualified `forward_target` fields. `pyguard.structure.LONG_DELEGATION_CHAIN` is reported at depth 3 or more with the forwarding chain as related locations, and `pyguard.structure.FRAGMENTED_DELEGATION` when a forwarding chain spans at least three files whose analyzed module-level functions all forward; both are advisory warnings in category `quality`, never change the exit code or blocking outcome, and can turn an otherwise passing status into `advisory`. Classes and other module statements do not disqualify a file, a module with a real function blocks only the fragmentation finding, test files are excluded, and an unparsable file keeps the existing `pyguard.structure.not_evaluated` incomplete evidence. The command remains absent from `pyguard check` and also runs through `audit` and `diagnose`. `maintainability.delegation` and `maintainability.async_delegation` are now `implemented` with resolved-chain, equivalent-simplification, DI/validation/boundary, argument/annotation/parameter/decorator controls, depth 2-versus-3, forwarding-cycle, test-file, module-with-real-function, async `return await`, un-awaited-async and non-async-target cases. (#23)
- PyGuard measures the advisory Python function graph in `pyguard structure` (#23 P5). The same in-scope files and test/exclusion rules as the module graph feed pyan3 2.9.0's defined `FunctionDef`/`AsyncFunctionDef` use edges; NetworkX condenses SCCs. Every function gets `function.fan_in` (distinct in-scope defined callers, `callers`), `function.fan_out` (distinct in-scope defined callees, `callees`) and `function.call_depth` (longest path between SCCs in `edges`, with no invented depth inside a cycle) at location file/line/symbol, and the project gets `function.recursive_components` (`components`) and `calls.unresolved` (`calls`). Repeated calls count once; a self-call is not its own caller or callee but still forms one recursive component, so `function.fan_in` differs from the unchanged `pyguard criticality` `criticality.in_degree` only for self-recursive functions (criticality counts the self-call once). `calls.unresolved` is a deterministic own-scope syntactic `ast.Call` site count, not a pyan3 placeholder/wildcard edge count. Each call site in a function's own scope is resolved when its target's terminal name (`Name.id`/`Attribute.attr`) matches a resolved in-scope callee (including a self-call), when it is a Python builtin `Name`, or when it is a name/attribute chain rooted at an imported name; every other call site is unresolved, including subscript/call-result callees, local aliases, parameters and closure variables, and receiver reads such as `obj.run()`. Nested function/class bodies are separate callers, lambda and comprehension bodies stay with the enclosing function, and nested decorators/defaults belong to the enclosing scope. Each call site counts once and receivers are never separate call sites; there is no alias or dataflow tracking. Module-level, external and out-of-scope calls are not edges. The function graph emits no findings and never changes the exit code or blocking outcome. Sources whose declared or BOM encoding is not plain UTF-8, including non-UTF-8 bytes that also decode as UTF-8, are mirrored as UTF-8 for pyan3 (decided by `tokenize.detect_encoding`) while reported locations stay original and pyan3's original inferred import root is preserved, even when an ancestor `__init__.py` marker is outside the requested scope; a file pyan3 cannot parse leaves the assessment incomplete with `pyguard.structure.not_evaluated`, while missing/broken pyan3 or NetworkX is an execution error. The command remains absent from `pyguard check` and also runs through `audit` and the `structure.module_graph` `diagnose` analysis. `structure.function_graph` is now `implemented` with the four criticality-semantics cases plus Tsguard-parity, resolved method/nested-function, mutual-recursion SCC depth, test-file-exclusion, unresolved-dynamic-call, encoded-source import-root, declared-non-UTF-8-bytes-that-also-decode-as-UTF-8, indirect/closure unresolved-call, builtin/import/in-scope resolved-call, local-alias/receiver-call and closure-alias controls, and unparsable-`not_evaluated`. (#23)
- PyGuard measures per-module coupling in the advisory runtime module graph (#23 P4b). `pyguard structure` now emits `module.fan_in` (distinct in-scope runtime importers) and `module.fan_out` (distinct in-scope runtime dependencies) for every module, using the same `structure` level and `modules` unit as Tsguard and `module.dependency_depth`, and reports `pyguard.structure.HIGH_MODULE_COUPLING` when a module has at least 3 importers and at least 8 dependencies. The thresholds are fixed constants with no configuration, and the finding is advisory (severity `warning`, category `quality`): it never changes the exit code or blocking outcome and remains absent from `pyguard check`. Human-mode `pyguard structure` and `pyguard audit` render coupling and cycle advisories from the same normalized adapter payload instead of analyzer prose. Imports under `TYPE_CHECKING:`, deferred function/method-local imports and external imports never count, out-of-scope/excluded/test modules are boundaries with no measurement, and a self-import remains one runtime edge and one cycle but is not counted as its own importer or dependency. The `structure.coupling` parity capability is now `implemented` with a 3/8 positive case, a human-mode rendering case that shows both coupling and runtime-cycle advisories, 2/8 and 3/7 negative cases, and TYPE_CHECKING-only, deferred, external, configured-exclusion and conventional-test-file boundary cases. (#23)
- PyGuard builds an advisory runtime module graph for Python projects with grimp 3.18 and NetworkX 3.7 (#23 P4a). `pyguard structure` reports in-scope runtime imports as `module.count`, `module.edges`, `module.cycles`, `module.type_imports`, `module.deferred_imports` and per-module `module.dependency_depth` (longest path between SCCs, never an invented depth inside a cycle), and emits one advisory `pyguard.structure.CIRCULAR_DEPENDENCY` warning per runtime strongly connected component, including self-loops. Cycles never change the exit code or blocking outcome, including when other findings are present; like Tsguard, a cycle can change an otherwise passing overall/gate status to `advisory`. Imports under `if TYPE_CHECKING:`/`typing.TYPE_CHECKING` are excluded and counted as type imports; imports inside function or method bodies are excluded from runtime edges/cycles and counted as deferred imports; external imports are not edges. Import roots come from the project layout, independently of graph scope: files under `<project>/src` use `src` as their root (including the default `.` scope and narrowed `--dirs` paths inside `src`), and every other file uses the project root. Identities are full dotted paths below those fixed roots (namespace directories included) and are never renamed from import names. Resolution inventories every Python file under the roots, so an existing out-of-scope target is a scope boundary with no edge or parent fallback; scope/exclusion/test filters only choose graph nodes. `from X import name` validates `name` against the full inventory (submodule, subpackage, or an AST-defined/exported `__init__` name) before the boundary applies, and namespace `from . import x`/`from pkg import x` validates `x` as a child module/package. Unresolved or invalid relative imports are never passed to grimp; a grimp resolver panic is incomplete `not_evaluated` evidence instead of an execution failure. A missing module inside the project package root, a duplicate module identity or an unparsable source makes the assessment incomplete with `pyguard.structure.not_evaluated` instead of crashing, while missing/broken grimp or NetworkX is an execution error. The command also runs in the informational `audit` group and as the `structure.module_graph` `diagnose` analysis; it is not part of `pyguard check`. grimp is pinned exactly at 3.18 in the dev-dependency manifest and hash-locked evaluation toolchain, and `pyguard doctor` reports its version. The `structure.runtime_graph` and `structure.false_positive_controls` parity capabilities are now `implemented` with runtime-cycle, self-loop, nested-package, namespace-package, namespace-relative-import cycle, acyclic-chain/depth, scope/test-exclusion, duplicate-identity, TYPE_CHECKING-only, external-import, external-name-collision, deferred-import, excluded-target, default-scope src-layout cycle, narrowed-scope boundary and missing-child, package-export, invalid-relative-import and unresolved-local cases. (#23)
- PyGuard applies a zero-config exception-handling baseline when the project root has no Ruff configuration. It adds `--extend-select S110,B012` to every Ruff lint invocation PyGuard owns (`check`/`ruff`, machine and human output, `diagnose` `ruff.lint`, and `fix`'s `ruff check --fix`) and records the `ruff.baseline_version` measurement (level `code`, location `.`, value 1, unit `version`). Both rules are blocking through the existing Ruff adapter: exit code 1 and a failed ruff gate. A project with `[tool.ruff]` or a `[tool.ruff.*]` table in `pyproject.toml`, `ruff.toml`, or `.ruff.toml` keeps exactly its current invocation with no extra flags and no measurement, so project `ignore` policy is preserved; unreadable or malformed configuration is treated conservatively as configured. `# noqa: S110` remains effective and S112 is not added. S110 keeps Ruff's default scope (`check-typed-exception = false`): it flags `pass`-only bare/`Exception`/`BaseException` handlers, not typed handlers such as `except ValueError: pass`, and an ellipsis handler is not flagged. The `quality.zero_config_exception_handling` parity capability is now `implemented` with positive, negative and boundary cases, including a logging-versus-pass contrast, a typed-exception limitation boundary, an ignored S110 project and Ruff's existing test-file coverage. (#23)
- PyGuard measures cognitive complexity for every function with complexipy 8.3.0, pinned exactly like radon and pyan3 in the dev dependency group and in the hash-locked Python evaluation toolchain. Each function is one `complexipy.cognitive` measurement at level `code`, unit `score`, threshold 20. A score strictly above 20 yields the advisory warning `pyguard.complexipy.cognitive_exceeded` (severity `warning`, category `quality`) that never changes the exit code or the gate/overall pass–fail status, including when no other complexity finding exists; exactly 20 is clean. `pyguard doctor` reports the complexipy version, and `pyguard diagnose` exposes the `complexipy.cognitive` analysis. The Python maintainability harness adds the `quality.cognitive_complexity` capability with an advisory-warning positive case; flat/no-finding, deeply nested never-blocking and test-file-exclusion negative cases; and nested-function-folding plus exact 20-versus-21 boundary cases. complexipy folds nested functions into the enclosing function, so pyguard keeps one outer measurement rather than inventing an inner symbol. (#23)
- Python maintainability parity eval harness (#23): `evals/python/maintainability.cjs` runs seeded `criticality` cases through the built PyGuard binary against fixtures it writes to a temp directory and emits the `maintainability.python` report (case set, capability and kind mirrored by `evals/maintainability-capabilities.json`). Every capability now carries a `pyguard` slot with status `planned`, `implemented` or `deferred`; `structure.function_graph` is seeded with positive, negative and boundary criticality cases (cross-module distinct callers, uncalled zero, single-caller dedup, self-recursion boundary), and P8 `change.native_duplication` is `deferred`. `evals/maintainability-parity.cjs` accepts the report as an optional second argument: `not_implemented` is accepted, `pyguard_maintainability_ready` requires every non-deferred capability to pass all three case kinds, `pyguard_cases_passed` tracks the seeded cases, and a failing Tsguard or Python case exits non-zero. CI runs the suite on all three OSes and feeds it to the parity job.

### Changed

- Tsguard and PyGuard pin `golang.org/x/sys` v0.49.0 (was v0.42.0) and `golang.org/x/term` v0.47.0 (was v0.41.0). The bump resolves advisory GO-2026-5024 (CVE-2026-39824: `NewNTUnicodeString` in `golang.org/x/sys/windows` truncates strings longer than the 16-bit `NTUnicodeString` size instead of failing), which is fixed upstream in v0.44.0. The advisory is Windows-only and not reachable from our code, which never calls `NewNTUnicodeString`. `tsguard/go.mod` raises its `go` directive to 1.26.0 because these releases require it, matching `pyguard`; no Go source changed.
- Python evaluation toolchain pins pyan3 2.9.0 (was 1.2.0). PyGuard's counting policy is unchanged: absolute-path inputs, distinct callers over pyan3 function-use edges, and Node `defined`/`filename`/`ast_node` filtering with `nodes`/`uses_edges` access. Upstream 2.x resolution changed: on `criticality-cross` it resolves function-to-function use edges that 1.2.0 left unresolved (2 there, 0 before), and parameter-annotation resolution can change caller counts — so symbols, edges and rankings can differ between the pins. 2.x also infers the analysis root from the given files (correct dotted module names for namespace packages such as `src`/`lib` without `__init__.py`) and drops files it cannot parse instead of failing the run; see Fixed below. (#23)
- Python evaluation toolchain pins mypy 2.4.0 (was 1.18.2). PyGuard's mypy integration is unchanged for the normal exit 0/1 paths: native `--output json` lines with native rule codes, exit 0 for a clean analysis and exit 1 for blocking findings. mypy 2.x adds `end_line` and `end_column` to each JSON line (`hint` was already emitted by 1.18.2), and its own defaults (`--local-partial-types`, `--strict-bytes`, native parser) can change which findings a project reports. (#23)
- Python evaluation toolchain pins pytest 9.1.1 (was 8.4.2); pytest-cov stays 7.1.0 and is compatible. PyGuard's pytest integration is unchanged and verified on 9.x: `pytest --cov --cov-fail-under=80` with `--cov-report=json` and `--junitxml` under `-o junit_family=xunit1`, the exit codes 0–5 (5 for no tests collected), native coverage JSON totals and JUnit file/line failure evidence all behave as on 8.x. (#23)
- The pytest 9.1.1 pin resolves advisory PYSEC-2026-1845 (CVE-2025-71176, untrusted `/tmp/pytest-of-{user}` directory handling, fixed upstream in 9.0.3) in the evaluation toolchain. (#23)
- Python evaluation toolchain pins certifi 2026.10.23 (was 2026.7.22) and filelock 4.2.4 (was 4.0.10); regenerating the hash-pinned lockfile also moves the implicit pip pin to 26.2.2 (was 26.2.1). The certifi bump resolves PYSEC-2026-4320 (revoked eMudhra intermediate CA certificates chaining to the bundled emSign ECC Root CA - G3), and filelock 4.2.4 resolves CVE-2026-112940, CVE-2026-112913, CVE-2026-112907, CVE-2026-112908, CVE-2026-112909, CVE-2026-112910, CVE-2026-112911, CVE-2026-112912, CVE-2026-112915, CVE-2026-112934, CVE-2026-112935, CVE-2026-112938 and CVE-2026-112939, all fixed upstream in 4.2.1. `pip-audit -r evals/python/requirements.txt --no-deps` reports no known vulnerabilities.

### Fixed

- PyGuard's criticality analysis reports source files skipped by pyan3 as an explicit failure instead of a quiet partial ranking. pyan3 1.2.0 raised on a syntax error; 2.9.0 only logs a warning and drops the file from `visitor.filenames`, which could previously exit 0 with functions missing from the ranking. The analyzer now compares the requested file set with `visitor.filenames` (same strings, so no path-normalization false positives) and fails with `adapter_failure`: the gate is `error`, the assessment `incomplete`, no `CRITICALITY.md` is registered, and the `analyze_criticality.py` helper exits 1 with the `adapter_failure` payload; the advisory `pyguard criticality` gate keeps exit 0 with gate status `error` and assessment `incomplete`. (#23)
- Test-runner detection recognizes pytest 9 configuration files: a `pytest.toml`/`.pytest.toml` `[pytest]` table and the `pyproject.toml` `[tool.pytest]` table (alongside the legacy `[tool.pytest.ini_options]`) now select pytest for the coverage gate. Projects that keep tests outside `tests/`/`test/` and migrated off `pytest.ini` are no longer reported as having no test runner. (#23)
- PyGuard reports mypy syntax aborts as structured evidence instead of a configuration failure. mypy 2.x writes native JSON diagnostics and exits 2 when errors prevent further checking; PyGuard keeps those lines as blocking `pyguard.mypy.<code>` findings (for example `pyguard.mypy.syntax`) with file, line, column and message, and adds a `pyguard.execution.analyzer_failure` execution error. The mypy gate is `error`, the assessment `incomplete`, and the run exits 1, so an aborted check can never pass. Exit 2 with empty or non-JSON stdout still reports `invalid_configuration`. (#23)

## [0.10.1] — 2026-10-24

**Upgrade note:** `tsguard change` now exits 1 when its assessment is incomplete. CI jobs that previously passed with an incomplete `change` assessment will now fail; see Changed below.

### Fixed

- Tsguard change: cognitive measurement no longer aborts with `Unexpected cognitive diagnostic` when user `biome-ignore` comments for other rules become unused, malformed or misplaced under the isolated cognitive config (`suppressions/unused`, `suppressions/parse`, `suppressions/incorrect`). User code and thresholds are untouched; other unexpected diagnostics still fail. `biome-ignore-start` cognitive suppressions now mark the measurement partial. Same failure existed in 0.9.0. (#27)

### Changed

- Tsguard `change` now exits 1 when its assessment is incomplete (missing/unresolvable baseline, analyzer error, partial measurement), consistent with `diagnose`. Advisory findings alone still exit 0; `check` is unaffected. (#27)
- `AGENTS.md` selects agent models by role, with a NaN transition rule. (#26)

## [0.10.0] — 2026-10-24

### Added

- `tsguard diagnose` and `pyguard diagnose` continue independent analyses after a failure and report per-analysis execution coverage, so failure investigations see every finding at once. Existing fail-fast commands and thresholds are unchanged.

### Changed

- Failure investigations in the Tsguard and PyGuard skills route through `diagnose`, and omitted findings are re-run with `--output json` first. The skills are split into a short router plus task workflows (`check`, `fix`, `security`, `review`) within the existing 700-word bundle limit.
- Agent-trace evidence uses schema 2 with per-session skill-file hashes: stale traces warn on pull requests and block releases (`OXGUARD_REQUIRE_CURRENT_TRACES`). Review and focused traces were re-recorded with fresh Codex agents.
- `AGENTS.md` is the single entry point for the contributor process; obsolete plans, evaluation snapshots and release history were removed from the docs.

### Fixed

- `diagnose` guards empty tool argument lists and exports Radon excludes once.

## [0.9.0] — 2026-10-16

Changes released in 0.8.0 (2026-10-10), 0.8.1 (2026-10-15) and 0.9.0 (2026-10-16). They were not cut into separate sections at the time.

### Added

- Release-tag version labels and `VERSION` metadata for packaged documentation
  and deployed skill bundles. Release archives and the main npm package include
  tagged docs; generated links target the matching Git tag. Hook redeployment
  refreshes skill versions after CLI upgrades. Pre-publication smoke checks reject
  missing/stale documentation metadata without rewriting repository source docs.

- Versioned zero-config Tsguard lint policy using Ultracite/Biome, preserving
  project syntax-lint and formatting policy.
- Advisory resolved delegation/handler smells and static module graph
  measurements, including cycles, fan-in/out, SCC depth and coupling.
- Explicit inert Git baseline comparisons for supported complexity displacement.
  Missing baselines remain nonblocking and not evaluated.
- Installed maintainability regression cases and explicit new Python parity
  gaps. Existing Level 1 checks and fail-fast behavior remain protected.
- Native `typed-lint` using pinned Oxlint/tsgolint semantic rules only: unsafe
  assignments/assertions and promise misuse block; unnecessary conditions are
  advisory. Biome retains syntax lint and formatting. Unsupported TypeScript 7
  configurations, unresolved types and scope limits remain incomplete.
- Advisory silent catch exits, literal promise rejection fallbacks and dropped
  rejected `allSettled` results in supported symbol-resolved `flatMap` paths.
- Async single-return forwarding modes and per-function branch nesting/source
  locations; structured FTA failures include first-file complexity context.
- Review-skill guidance reads the target project's `AGENTS.md` and separates
  analyzer findings from helper, failure-policy and logging-owner judgments.

### Changed

- Remove stale v0.8 candidate labels from current guides. Explain matching
  installed binaries, embedded skills and repository documentation through the
  same release tag; preserve historical plan version names.

- Split Tsguard and PyGuard consumer skills into short task routers, four
  workflows, capped at 700 words per complete language bundle. Remove OxGuard release procedures
  from consumer instructions. Embed and deploy the complete bundles for Claude,
  Codex and Copilot, with project instruction pointers and existing-file protection.
  Compare old/new skills with fresh agent actions; fingerprint every task guide so stale captures fail the existing readiness gate.

- Refresh the canonical Tsguard and PyGuard skills for independent security
  scans, reviewed dependency exposure, strict result states and verified-input
  reuse. Remove separately maintained Cursor rules and their deployment; retain
  optional Cursor execution hooks and preserve existing project rule files.
  Refresh real agent captures and cover the new guidance in the existing evals.
- Update Secretlint and its recommended preset 13.0.6 → 13.0.7; Oxlint
  1.87.0 → 1.88.0 with oxlint-tsgolint 7.0.2003 → 7.0.2004; FTA
  3.0.1 → 3.1.0; Knip 6.38.0 → 6.41.0; and jscpd 5.3.2 → 5.4.1.
  Preserve Node support, analyzer policy and existing quality thresholds.
- Upgrade paired Vitest and coverage-v8 from 5.0.2 to 5.0.4; correct the
  packed-consumer test fixture to use the bundled Vitest globals through
  `globalThis` without declaring Vitest as a project dependency. Keep the
  fixture Biome-formatted, with an idempotent fix check, and verify that
  Ultracite rejects an undeclared dependency without disabling the rule.
- Upgrade the pinned npm lint toolchain to Ultracite 8.0.1 and Biome 2.5.15.
  Preserve the existing Biome preset, project-selected lint configurations,
  cognitive complexity limit of 20, schema-1 output and advisory behavior.
  Raise supported Node.js 22.x to 22.18+ as required by Ultracite 8;
  keep Node.js 24.x and 26+ support. Add package and runtime compatibility tests.
  This does not resolve the transitive `fast-glob → micromatch → braces`
  vulnerability (CVE-2026-93687); dependency acceptance remains blocked until
  that path is removed or an approved mitigation is documented.
- `check` includes applicable maintainability, duplication and change
  analysis through the existing schema-1 contract. Updated agent guidance explains
  advisory evidence and incomplete assessments.
- Tsguard maintainability readiness is independent of deferred new Python
  capabilities. Its blocking order now includes typed lint after TypeScript
  compilation; native semantic compatibility limits are documented explicitly.

## [0.7.2] — 2026-10-09

### Fixed

- Release validation now reads the requested tag from the dispatch input or
  pushed ref before propagating the verified tag and commit to downstream jobs.
  The `v0.7.1` attempt failed before publishing any release or npm packages.
- Standalone Tsguard verifies pinned Opengrep binaries in the OS user cache
  outside the scanned project. Missing or untrusted SAST engines block checks.
- Root-wide SAST passes explicit project targets without `node_modules` or
  `.git`, avoiding scanner discovery stalls in Windows pnpm dependency trees.
- PyGuard executes embedded analysis helpers from private temporary copies
  instead of trusting project-local `tools/analysis` files. Secrets scanning
  receives the requested directory scope.
- Generated agent hooks and skills stay inside the selected project and use
  trusted command references.
- Bundled agent skills and installation documentation describe the hardened
  engine and helper behavior.

### Removed

- Obsolete Kiro hook generators and agent templates. Supported integrations
  remain documented in the README.

## [0.5.2] — 2026-06-30

### Changed

- **tsguard — FTA gate excludes conventional test files by default** — `*.test.*`,
  `*.spec.*`, and directories `__tests__/`, `__mocks__/`, `__fixtures__/` are excluded
  from FTA scoring. Test files are intentionally repetitive; the maintainability index
  doesn't apply to them. Lint and coverage gates still enforce quality on test code.
  Project-root `fta.json` exclusions are merged in automatically. Configure per-project
  in `oxguard.toml`:

  ```toml
  fta-exclude-tests = false          # re-enable FTA scoring on test files
  fta-exclude = ["*.pbt.ts"]         # add project-specific patterns
  ```

- **pyguard — complexity gates exclude conventional test files by default** — `test_*.py`,
  `*_test.py`, `conftest.py`, and the `tests/` directory are excluded from radon cc/mi/hal,
  Halstead, and type-annotation complexity gates. Ruff and coverage still gate test code.
  Configure per-project in `pyproject.toml`:

  ```toml
  [tool.pyguard]
  exclude-tests = false          # re-enable complexity gating on test files
  exclude = ["*/fixtures/*"]     # add project-specific patterns
  ```

## [0.5.1] — 2026-06-30

### Changed

- **Default scan scope is now `.` (project root)** — both `tsguard` and `pyguard` previously
  defaulted to opinionated directory lists (`src,cdk` and `functions,cdk` respectively).
  The new default scans from the project root so the gate works out of the box on any
  layout without requiring `--dirs`. Override per-project with `--dirs src,lib` or set
  `dirs` in `oxguard.toml` / `[tool.pyguard]`.

## [0.5.0] — 2026-06-30

### Added

- **Multi-tool skill deployment** — `tsguard setup` / `pyguard setup` now writes both a
  hook config *and* an AI skill or instructions file for each selected tool:
  - Claude Code → `.claude/skills/{tool}/SKILL.md` (full 8-step interpret-and-fix skill)
  - Cursor → `.cursor/rules/{tool}.mdc` (agent rule triggered on file edit)
  - GitHub Copilot → `.github/copilot-instructions.md` (appended block, idempotent)
  - Codex CLI → `AGENTS.md` (project-level instructions with all gate commands)
  - OpenCode → `.opencode/plugins/{tool}/index.ts` + `opencode.json` (plugin)
  - Kiro → `.kiro/agents/{tool}.json` (agent definition with prompt + postToolUse hook)
- **Skill source files in binary** — skill content for all 6 tools is embedded in the
  binary at build time (`//go:embed skill/`), so deployed files are always in sync with
  the installed version.
- **`oxguard.toml` config file** (tsguard) — projects can set `dirs`, `exclude`,
  `fta-score-cap`, and `timeout` at the repo root instead of passing CLI flags every time.
  CLI flags still take precedence. See `tsguard --help` for the merge order.

### Changed

- **tsguard security stack** — replaced Python-dependent `detect-secrets` + `semgrep`
  with fully Node-native tools. Zero Python required on the dev machine:
  - Secrets: `secretlint` + `@secretlint/secretlint-rule-preset-recommend` (npm devDep)
  - CVEs: PM-native `npm audit` / `pnpm audit` / `yarn audit` (informational) +
    `audit-ci` with threshold config (hard gate)
  - SAST: **Opengrep** — a self-contained project-local binary (~50 MB, LGPL-2.1,
    bundles its own runtime). Downloaded by `tsguard setup` into
    `node_modules/.cache/oxguard/opengrep`. No pip, no uv, no global writes.
    Prints `[SKIP]` if binary is absent; run `tsguard setup` to download.
- **Dirs scoping** — `--dirs` and `--exclude` flags are now wired into every gate
  (lint, FTA, types, coverage, security), not just security. Default excludes now
  include `.agents`, `.claude`, `.opencode`, `.kiro`, `skills` so AI tool config
  directories are never scanned.
- **PM audit is now informational** — PM-native `npm audit` output is advisory; `audit-ci`
  is the hard gate (configurable via `.auditcirc.json`).

### Fixed

- tsguard: HTTP timeout added to Opengrep binary download (no more silent hang on slow
  connections).
- tsguard: lockfile detection now walks parent directories, so monorepos with a root
  lockfile are detected correctly from a sub-package.
- tsguard: `vitest` and `@vitest/coverage-v8` major version mismatch now fails with a
  clear error instead of a silent coverage skip.
- tsguard: `secretlint` now receives positional directory args instead of a glob pattern,
  fixing false negatives on some project layouts.

### Removed

- tsguard: `detect-secrets` and `semgrep` are no longer installed or required. Projects
  that had these in devDependencies can remove them.
- pyguard: `semgrep` removed from required uv dev deps (it was listed but never invoked).
- `install.sh`: removed orphaned `~/.local/share/oxguard` analysis copy (the binary never
  read it; analysis scripts are deployed per-project by `pyguard setup`).

## [0.4.2] — 2026-06-07

- fix(tsguard): walk parent directories when detecting package manager lockfiles

## [0.4.1] — 2026-06-06

- fix(tsguard): validate vitest and coverage-v8 major version alignment
