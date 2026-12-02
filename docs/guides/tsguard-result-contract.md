# Tsguard agent and JSON result contract

Install the project-local distribution, then select an output mode:

```sh
npm install -D @oxguard/tsguard
npx --no-install tsguard check --output agent
npx --no-install tsguard check --output json
npx --no-install tsguard types --root /path/to/project --output json
```

Commands come first, followed by flags. Analysis commands support `human` (default), `agent`, and `json`. Setup, hooks and doctor retain their human interfaces; selecting a structured mode for those commands is an input error. Help and version remain their existing text interfaces.

## One normalized contract

Tsguard and PyGuard now use the same Go `contract` module for schema-1 records, finding identity, JSON and agent reporting. Language-specific adapters remain in each CLI. See [Python outputs](pyguard-result-contract.md) for Python analyzers and deployment requirements.

Go adapters create a `RunResult` before the agent or JSON reporter runs. The Node launcher still only resolves native packages and forwards the process. Neither reporter parses the rendered human CLI. Human commands retain the existing tool output and `[OK]` / `[FAIL]` rendering.

Launcher failures (unsupported platform, missing native package, version mismatch, or native startup failure) occur before Go starts. They retain the existing stderr/exit interface; only a started Go CLI can produce `RunResult`.

Schema version `1` has these fields, including empty arrays on success:

| Field | Meaning |
|---|---|
| `schema_version` | String `"1"`; breaking contract changes require a new version |
| `status` | `pass`, `fail`, `error`, `advisory`, or `skipped` |
| `assessment` | `complete` or `incomplete`; all requested gates must run with supported normalization |
| `gates` | Ordered execution/normalization records, including fail-fast `not_run` steps |
| `command` | Requested analysis command |
| `exit_code` | Compatible process exit code |
| `findings` | First-class normalized quality or execution records |
| `measurements` | FTA scores, global/per-file coverage, duplication percentage and function/method `criticality.in_degree` values |
| `artifacts` | Generated `CRITICALITY.md` and optional full log-file reference |
| `diagnostics` | Gate, channel, ID and project-relative path for each raw analyzer stream |
| `notices` | Optional array of informational strings; omitted when empty; never changes exit code, status, findings or completeness |

Each finding has `id`, `level`, `gate`, `rule`, `severity`, `status`, `category`, `evidence` and a `diagnostics` array of diagnostic IDs. `location` is optional and contains `file` plus one-based `line` / `column` and a function/method `symbol` when known. FTA and coverage findings include numeric `observed` and `threshold`. Duplicate findings expose the second location in `related`; dependency symbols disambiguate package identity. `remediation` is optional; this contract does not invent a source fix when the analyzer provides none.

Rules preserve TypeScript codes, Biome categories/rule names and Opengrep `check_id` values. Tsguard-owned rules include `tsguard.fta.score_exceeded`, `tsguard.criticality.ranked`, `tsguard.<gate>.failed`, and `tsguard.execution.<category>`. IDs are the rule plus a SHA-256 of gate, rule, project-relative location, line, column, symbol and related locations when present. They do not hash English messages, measurements, absolute project roots, timestamps or PIDs. Location changes can change an ID. No cross-revision identity or baseline comparison is promised.

Findings are sorted by execution-error/blocking/advisory priority, gate, location and ID; measurements by file, metric, line and symbol. Tool execution order remains lint → FTA → types → typed-lint → coverage → security. JSON has no raw `output` field, no elapsed-time fields and no display truncation. Finding details describe executed analyzers; ordered gate records explicitly identify unexecuted fail-fast steps.

## Semantic outcome and process code

| Finding category | Agent action |
|---|---|
| `quality` | Inspect the named rule, location and evidence |
| `tool_missing` | Restore the executable/module/test runner |
| `timeout` | Inspect runtime and per-tool timeout |
| `invalid_configuration` | Correct invocation or configuration |
| `dependency_failure` | Check registry/network availability; do not assume a source defect |
| `lock_contention` | Wait for the other instance or inspect the lock |
| `startup_failure`, `interrupted`, `diagnostics_failure`, `lock_failure` | Resolve the execution environment |
| `adapter_failure` | Inspect the tool's structured-output compatibility |
| `analyzer_failure` | Inspect explicit analyzer error records |
| `artifact_failure` | Restore permission to write the generated report |
| `unclassified_failure` | Inspect this gate's diagnostics; cause is not yet known |

Finding `status` is `blocking`, `advisory`, or `execution_error`. A run with execution errors has `status: error`; blocking findings produce `fail`; non-blocking findings produce `advisory`. An analyzer failure without a supported adapter uses a stable gate-level `unclassified_failure`, never a guessed source rule. Known npm/Node transport and module-resolution error records are detected before fallback. Arbitrary English sentences are not exhaustively parsed.

Codes stay 0 for passing/advisory completion, 1 for blocking analyzer failures, 3 for invalid invocation/root/configuration, and 4 for lock contention. Native partial scan diagnostics and advisory commands can expose `error` with code 0; check semantic status as well as the process code. Failed decoding of required structured output returns code 1 rather than claiming a pass.

Human heavy commands retain pipe refusal (code 5, `pipe_refused` internally). Structured output is designed to be captured and accepts piped stdout without `--allow-pipe`. This is an explicit mode-specific policy, not a gate change.

Unknown flags, missing values, invalid numbers and invalid output modes now fail instead of silently using defaults. `--timeout` and `--max-fta-score` are positive integers; `--tail` is a non-negative integer. `--root` must directly contain `package.json`; omitting it retains upward cwd discovery. Structured modes fail on malformed or unreadable `oxguard.toml`; human mode retains its warning and fallback behavior. CLI > file > defaults remains unchanged.

## Bounded output and drill-down

Agent output shows semantic status, command, primary gate, total finding count, and at most ten findings. Each finding has one rule/location/category/status line and one bounded evidence line. Dynamic text is reduced to one line, control characters are removed, and fields are capped at 240 UTF-8 bytes. The result is at most 27 lines and 6 KiB. An optional `notice:` line shows the first informational notice (JSON retains the full strings). Extra findings are counted with `omitted`; JSON contains all normalized records available from the executed analyzers.

```text
FAIL
command: types
gate: types; assessment: complete; not_run: 0; partial: 0
findings: 2
TS2322 src/order.ts:41 [quality/blocking]
Type 'string' is not assignable to type 'number'.
TS2345 src/service.ts:18 [quality/blocking]
Argument has the wrong type.
diagnostics: node_modules/.cache/oxguard/diagnostics/diagnostic-001-types-stdout.log (paths in --output json)
```

Structured modes automatically save full stdout and stderr separately under `node_modules/.cache/oxguard/diagnostics/`. The IDs and paths are deterministic for the invocation order. Each stream is written from byte zero, and adapters read full stdout independently of the runner's 2 MiB raw-memory window. Diagnostics are mutable cache files: later invocations can overwrite matching paths. Copy them if evidence must survive another run. They are not snapshots.

`--tail` still limits human display; it never limits normalized findings. `--log-file` still appends the combined full analyzer stream and is listed as an artifact. Relative log paths retain their invocation-cwd meaning even with `--root`; the artifact reference is made relative to the analysis root. It is optional for agent invocation. Raw analyzer content is available only through these diagnostic files.

## Adapter coverage and limits

| Analyzer | Deterministic extraction |
|---|---|
| TypeScript / tsc | `--pretty false`, TS code, project-relative file, line, column, primary message; global compiler errors are configuration failures |
| FTA | Native JSON on success; native first score-cap stderr record on failure; score/threshold finding and measurement |
| Packaged Biome/Ultracite | Biome JSON diagnostics with all diagnostics enabled, rule/category, severity, file and position |
| Criticality | TypeScript compiler emits resolved function/method nodes and caller → callee edges; Go deduplicates, ranks and reports |
| Opengrep 2.1.0 | Native JSON results/errors; preserve rule IDs and positions; `--error` continues to make every match blocking |
| Coverage | Native Istanbul JSON summary from Vitest/Jest/c8/nyc; global existing thresholds and per-file measurements; Vitest/Jest JSON test failures |
| Secretlint | Native JSON rule IDs and positions; normalized evidence excludes secret values |
| Dependency audit | Native npm/pnpm JSON and Yarn classic event advisory IDs as informational findings; native audit-ci policy decision as a separate blocker |
| Knip | Native JSON issue types, symbols and positions, advisory |
| jscpd | Native JSON duplicate pairs, related positions and duplication percentage, advisory |
| Native typed lint | Five upstream Oxlint/tsgolint rules retain typescript/rule IDs and positions; native type/configuration incompatibility is partial, not a pass |
| Other lint backends and unsupported details | Stable gate-level fallback with partial normalization and diagnostic references |

FTA 3.1.0 exits before printing JSON when the cap is exceeded. The adapter reads its exact fixed first-failure record instead of rerunning the analyzer or changing the cap. Therefore a failed FTA invocation exposes only the first failing file, matching existing fail-fast behavior. Its structured complexity-context adds function branch counts, maximum nesting and graph source locations for that file, without inventing per-function FTA scores. Successful JSON supplies measured files; FTA's existing small-file exclusions still apply.

Biome's JSON format is upstream-labelled experimental; its pinned package version is unchanged. Unexpected or malformed supported JSON becomes `adapter_failure`. Standalone Ultracite and packaged ESLint/Oxlint paths retain their existing backend and use the stable gate-level fallback. Native tsc primary messages are extracted; additional indented explanation remains in diagnostics.

## PyGuard criticality parity

```sh
npx --no-install tsguard criticality --output agent
npx --no-install tsguard criticality --output json
npx --no-install tsguard audit --output json
```

`criticality` uses the selected `--dirs` and `--exclude` scope. It builds a static function/method caller → callee graph with the TypeScript compiler, counts **distinct callers** (in-degree), sorts descending with stable location ties, and overwrites `CRITICALITY.md` with up to 30 functions having callers. Repeated calls from one function count once; a resolved recursive self-call counts once. Every discovered function, including zero-caller functions, has a JSON measurement. The top 30 have `tsguard.criticality.ranked` advisory findings. Agent output uses the existing ten-finding bound; the full ranked table is in the report. Generic JSON ordering follows the contract above; rank is in each criticality finding's evidence and the Markdown table.

`audit` now runs criticality before the existing dead-code and duplicate checks. All three remain advisory, with exit 0; execution failures remain explicit `status: error` records. `check` includes typed lint after types; criticality remains advisory. The compiler analyzer is embedded in the native binary. It emits graph data; Go owns ranking, reporting and artifacts. The npm launcher is unchanged with package-owned compiler/runtime dependencies. Standalone use requires Node and project-local TypeScript; npm use resolves the package-owned compiler unless the project explicitly declares its own compiler, matching the existing type-check path.

This is static resolved-call parity, not a runtime dependency proof. Scope covers `.ts`, `.tsx`, `.mts` and `.cts`, excluding declarations and symlinked source paths. Imports and compiler path aliases resolve using root `tsconfig.json` options. Project-reference traversal, JavaScript sources, module-level calls, implicit getter calls and JSX component invocations are not counted. Calls to external or out-of-scope functions and unresolved dynamic calls are excluded from edges and counted together in the report. TypeScript cannot prove all runtime targets of aliases, callbacks, reflection or polymorphic calls; the graph records the implementation the compiler can resolve. A failed run does not claim an existing report as a newly generated artifact. Raw graph data is available in the stdout diagnostic file.

Tsguard now adds scoped module/function graphs, cycles, fan-out/depth, sync/async forwarding and inert Level 3 comparisons. PyGuard new maintainability parity remains deferred independently. The skill requires complete JSON retrieval and distinguishes analyzer findings from project-context review judgments. See [implemented scope](../maintainability.md).

## Assessment completion

`status` describes findings; `assessment` describes the requested analysis's completeness. A blocking finding can be completely normalized, while a passing unsupported adapter has a partial assessment. Each requested gate has `status` (`passed`, `advisory`, `failed`, `error` or `not_run`) and `normalization` (`complete`, `partial` or `not_run`). Gate records preserve execution order and aggregate multiple invocations without erasing earlier failures. Errors, unexecuted gates and partial normalization make the assessment incomplete. Focused `change` exits 1 when its assessment is incomplete (no or unresolvable `--baseline`, analyzer error, or partial cognitive measurement), matching `diagnose`; it previously exited 0. Its advisory findings alone still exit 0. Inside `check`, change remains advisory and does not alter the exit code. The bounded agent summary includes assessment and not-run/partial counts; use JSON to identify those gates before claiming approval.

Coverage thresholds remain global; per-file measurements do not introduce per-file blocking policy. Native reports are registered as artifacts under the owned cache and refreshed before execution. Missing or unsupported report shapes produce adapter failures. Detailed test messages, source fragments, fix metadata and other upstream fields remain drill-down artifacts rather than a promise to reproduce every native field. A stale report cannot certify a new run.

Package-manager vulnerability findings remain informational, including allowed advisories. audit-ci alone decides whether the existing severity/allowlist policy blocks. Its full JSON report does not identify which individual advisory policy rejected, so the normalized blocker is `tsguard.dependencies.policy_failed`, not a guessed per-advisory policy decision. Unsupported audit schemas remain partial execution failures.

Scored native evals cover coverage thresholds, failed tests, no-test collection, local Opengrep findings, Secretlint findings and controlled dependency advisories. Structured Vitest enables report generation on test failure so quality findings remain available with coverage evidence. Secretlint uses native `loc.start` with zero-based columns converted to the contract's one-based columns. The CLI currently invokes audit-ci with `--moderate` and does not pass `--config`; automatic loading of project allowlist files is not implemented by this PR. Adapters preserve the policy result actually returned by audit-ci.

## Diagnose analyses

`npx --no-install tsguard diagnose --output json` runs every independent analysis (lint, fta, types, typed-lint, coverage, secrets, dependencies, security, maintainability, duplicates, change) instead of stopping at the first failure; `check` and `fta` keep their fail-fast behavior. Diagnose never installs tools: `npx` invocations add `--no-install` with `npm_config_offline=true`; `pnpm exec`, `yarn exec` and the packaged runtime use only installed tools. In human mode it refuses a piped stdout unless `--allow-pipe`; prefer `--output json`.

JSON adds an `analyses` array alongside `gates`. Each entry has `name`, `gate`, `status` (`passed`, `advisory`, `failed`, `error` or `not_run`), `normalization` (`complete`, `partial` or `not_run`), a `reason` when incomplete, and `diagnostics` IDs. Any errored, not-run or partial analysis makes `assessment` `incomplete`. Exit 1 means blocking findings, execution failures or incomplete assessment.

FTA collects scores with a separate ceiling recorded as the `fta.collection_score_cap` measurement, so every policy violation in successfully collected results is reported in one run; a failed collection marks the inventory incomplete. Findings and `fta.score` measurements still use the effective policy threshold (`--max-fta-score`, default 60).

## Dependency exposure reviews

All security engines run even if another security engine fails. Native audits still
scan every dependency, and complete reports remain in the diagnostic artifacts.
A development dependency is not automatically safe: tools can execute in CI and
can affect shipped artifacts. Unreviewed exposure keeps the existing blocking
policy (audit-ci severity policy for TypeScript; pip-audit findings for Python).

An optional `.oxguard-dependency-policy.json` accepts a **specific package and
advisory** only after a review concludes that the product is not exposed and
explicitly accepts the tooling risk. It is a reviewed risk decision, not automatic
reachability analysis. Bind it to SHA-256 hashes of the exact manifest and lockfile:

```json
{
  "inputs": {
    "package.json": "<sha256 of current manifest bytes>",
    "package-lock.json": "<sha256 of current lockfile bytes>"
  },
  "reviews": [{
    "ecosystem": "npm",
    "package": "affected-build-tool",
    "advisory": "GHSA-example",
    "scope": "development_tool",
    "product_exposure": "not_exposed",
    "tooling_risk": "accepted",
    "reason": "Record the advisory's affected operation, product exclusion evidence, CI exposure and accepted risk here."
  }]
}
```

`scope` accepts `development_tool` or `ci`. Unknown exposure, missing reasons,
invalid input hashes and changed manifests/lockfiles cannot authorize exceptions.
Malformed or stale policy reports an execution error and retains native findings.
Do not add a review based only on a package's dev flag. Reassess the decision when
source, packaging or CI changes could alter exposure; hashes detect dependency
changes, not behavioral reachability changes. Reviewed findings remain visible as
advisories with the reason and the original advisory ID. No exceptions are shipped
with OxGuard.

TypeScript also accepts `pnpm-lock.yaml` or `yarn.lock` input hashes; every
existing supported lockfile must be bound, so another package manager cannot
reuse a review of a stale lockfile. A native
policy failure is advisory only when every reported advisory is covered by a
matching review. Ambiguous or indirect-only audit paths stay blocking. Existing
audit-ci thresholds are unchanged; this review file does not create a general
allowlist or suppress the full package-manager audit.

Opengrep 2.1.0 retains the normalized `check_id`, path, start line/column, message, severity and errors contract. `engine_kind` changes upstream from `OSS` to `Opengrep`; it is not part of the normalized result. Security policy, rule sources and blocking exits are unchanged.

### Security scan scope

The security gate scans the root entries of the project (never `node_modules` or `.git`) and selects files in three layers:

| Layer | Source | Project `.semgrepignore` can change it? |
|---|---|---|
| Baseline | Version-control metadata (`.git`, `.svn`, `.hg`, `_darcs`, `CVS`), `build/`, `vendor/`, `dist/`, `*.min.js`, `.env/`, `.tox/`, `node_modules/`, `.npm/`, `.yarn/`, `.venv/`, `_opam/`, `_build/`, `_cargo/` (the Opengrep 1.23.0 default list without its test paths) | No; it can only add exclusions |
| OxGuard exclusions | Built-in directories (`node_modules`, `dist`, `.next`, `build`, `coverage`, agent directories), `oxguard.toml` `exclude` and `--exclude` | No |
| Test defaults | `test/`, `tests/`, `testsuite/`, `*_test.go` | No; controlled by `security-exclude-tests` in `oxguard.toml` (default `true`) |

A project `.semgrepignore` remains supported and follows Opengrep 2.1.0 (gitignore-like) semantics, including nested files. OxGuard does not parse or write ignore files and passes `--project-root .` only outside Git (inside Git, Opengrep keeps its native Git root and `.gitignore` handling). With `security-exclude-tests = true` (the default), OxGuard always supplies the test defaults as `--exclude` arguments, regardless of ignore files. With `false`, OxGuard supplies no test excludes; Opengrep still skips nested test paths when its project root has no `.semgrepignore` (the Git root inside Git, otherwise the scan root). In that situation one informational notice per run explains the limitation and gives the path where an empty `.semgrepignore` makes nested tests scanned; a scan-root file alone does not replace Opengrep's built-ins in a Git subproject. The notice appears in human output, the agent `notice:` line and JSON `notices`, without changing the exit code, status, findings or completeness. Minified files (`*.min.js`) are never scanned, root-level files included; this owner-approved reduction removes an explicit root minified file that 1.23.0 scanned, and a project whose root holds only minified files gets a clean, complete result without an Opengrep run. Other root-level files remain scan targets whatever the exclusions say. OxGuard exclusions keep their shipped meaning: each entry matches at any depth (a leading or trailing `/` does not anchor), and repeated slashes collapse, and an `oxguard.toml` entry that is empty or only slashes is rejected as invalid configuration (owner-approved hardening: under 1.23.0 it excluded every file below the root entries; `--exclude foo,` was already rejected by the CLI). An unreadable directory that is excluded does not abort the scan (owner-approved difference: 1.23.0 exited 2); an unreadable top-level root entry that is not excluded still fails, reported by Opengrep as a scan error (`analyzer_failure`); an unreadable directory below a root entry is skipped silently, as with 1.23.0. See the [migration report](../opengrep-2.1-migration.md#target-scope-and-semgrepignore) for the measured compatibility matrix.
