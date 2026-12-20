# Scoped threshold boundaries for issue #268

This design covers [issue #268](https://github.com/OpenRAE/changeling/issues/268).
The inspected revision is `ae58d16a93dfd4d6b008e2074a557e1322565ad8`.
It describes proposed behavior, not an implementation sequence or an available feature.
The companion [design input](../../.architecture/designs/268.json) records the affected boundaries.
Existing ADRs 0015 and 0017 cover report compatibility; no new ADR or architecture model change is needed.

## Ownership and selection

Keep the gate in `internal/report`, using immutable `report.Results` and `report.Completed` values after a successful run.
Extend the existing `assessmentDecision` and `decideAssessment` boundary.
Do not add another decision in `cmd`, a serializer, or the HTML viewer.

A threshold scope selects outcomes for assessment; it does not select mutations for execution.
Keep the overall result and every requested scope independent, and require every active gate to pass.
Overlapping package and function scopes are permitted.
Count each mutant once within each scope; never sum scope counts into the overall counts.

The population remains the mutants created by the current run.
Preserve scan-directory, file/function filters, exclusions, enabled types, build tags, diff selection, ignore directives, and equivalent annotations.
A package gate during `--diff` describes that selected population, not proof about every mutant in the package.
Name that limitation in the threshold guide.
Do not widen coverage, test selection, discovery, dependency analysis, or schemata builds to satisfy a gate.
Cancellation or an execution/discovery error must still prevent assessment of partial results in `runUnleash`.

## Configuration contract

Use the existing repeatable string-array flag binding, rather than introduce object-valued flags or configuration maps keyed by function names.
Add `--threshold-scope`, bound to `unleash.threshold.scopes`, with default `[]`.
Each string expresses one metric for one exact scope:

```text
<package-import-path>[#<Function-or-Type.Method>]=<metric>:<minimum>
```

The metric is `efficacy` or `mutant-coverage`.
Use the existing finite percentage range, `0` through `100`; `0` disables that rule.
A package and function are separate parsed fields, not one ambiguous dotted name.
For example, the future configuration can express both checks without changing the execution target:

```yaml
unleash:
  threshold:
    scopes:
      - "example.com/app/payments=mutant-coverage:90"
      - "example.com/app/payments#Authorize=efficacy:95"
```

The CLI repeats the flag for multiple rules.
`CHANGELING_UNLEASH_THRESHOLD_SCOPES` uses the existing space-separated string-list conversion.
The effective list replaces a lower-precedence list; do not merge rules across configuration sources.
Preserve changed flag, environment, file, and default precedence, including the existing priority of programmatic test overrides.

Verify actual Cobra/pflag/Viper binding, not only direct configuration setters.
Reuse `stringArraySetting` where command-side retrieval needs the changed flag's exact slice.
Never implement a flag-only branch that skips environment or file values.

Keep one narrow parser and parsed rule type in `internal/configuration`, shared by validation and effective rule retrieval.
Keep numeric parsing and the finite percentage predicate shared with the existing percentage validation where practical.
Do not manufacture Viper keys for each scope or introduce a general policy language.
Validate before module discovery, workdir creation, or coverage, including in dry runs.

Reject empty items, missing or extra delimiters, unknown metrics, malformed numbers, nonfinite values, and percentages outside the range.
Reject whitespace and control characters within a rule, absolute/native filesystem paths, traversal, globs, regexes, and package recursion syntax.
Use the existing `golang.org/x/mod/module.CheckImportPath` dependency for package syntax.
Use Go identifier checks for `Function` or `Type.Method`, with exactly one optional method separator.

Reject duplicate `(package, function, metric)` rules, even if their limits agree; allow different metrics for the same scope.
Do not lowercase values: Go names are case-sensitive, and Viper map keys would lose that distinction.

Reuse `Validate`, `invalidValue`, and `errors.Join` for deterministic, key- and item-index-specific errors.
Quote offending strings; do not dump a raw list or configuration map.
Semantic validation belongs here, rather than a second parser in report or a new runtime JSON Schema engine.
The editor schema adds an optional array leaf with default `[]` and nonempty string items.
Describe the grammar there; an editor shape check does not establish semantic validity or a runtime match.
Keep the schema's existing unknown-property policy.

## Canonical scope identity

Derive the package import path from `Results.Module` and the slash-separated directory of `Completed.ModuleFile`.
The root directory `.` denotes the module itself.
Use module-relative physical identity, including when the scan starts below the module root.
Never use `Position.Filename`, `//line` names, package declaration names, test-selection packages, working directories, or suffix matching.
Match the package exactly: `example.com/app/pay` does not match `example.com/app/payments` or its children.
Do not load packages or parse source again to resolve threshold rules.

Reuse `computeMutantIdentity`, `moduleRelativePath`, `completedFromResult`, and `funcDeclName` as the metadata producers.
`Completed.Function` already gives `Name` or `Type.Method`; pointer and generic receivers normalize to the base type.
Nested literals belong to their enclosing named declaration.
Package initializers have no function identity and match only package scopes.
Multiple `init` declarations share the existing `init` identity; a rule for `#init` combines them in that package.
Do not change existing function names, persistent IDs, or the `gremlins-mutant-v1` domain.

With active rules, require valid module and physical file metadata for the results being grouped.
Do not silently guess missing metadata from display paths or drop malformed outcomes.
Reuse `fs.ValidPath` and existing report field validation predicates where applicable.
An invalid completed record is an ordinary data error, not a threshold failure or a missing scope.
Without scoped rules, preserve compatibility for callers that supply older minimal `Completed` values.

## Scores and decisions

Reuse `reportMutationStatus` and the score calculation in `newReport` for both overall and scoped counts.
Factor a small report-local counting/scoring operation if needed; do not construct a complete rendered report per scope.
Keep aggregation independent of source retention, file groups, sorting, and configuration lookup.
Do not retain ASTs, worker state, copied source, or a mutant slice for each scope.

| Condition | Required behavior |
| --- | --- |
| Normal score | Efficacy is `KILLED / (KILLED + LIVED) × 100`; coverage is `(KILLED + LIVED) / (KILLED + LIVED + NOT COVERED) × 100`. |
| Zero denominators | Preserve the current zero-score rules. An uncovered-only or inconclusive-only matching population can fail an active percentage minimum. |
| Other statuses | Preserve exclusion of timed out, memory error, nonviable, skipped, equivalent, and runnable mutants from normal score denominators. |
| Matching population only skipped/equivalent | Preserve the existing percentage bypass. Report `not assessed`, never claim that the minimum was demonstrated. |
| Active rule with zero matching mutants | Report `no matching mutants` with the exact scope and metric; fail that rule. Never silently pass a misspelled or excluded critical scope. |
| Disabled rule | Report it as disabled; zero disables both comparison and missing-match failure. |
| Dry run, including empty | Show each scope and its dry-run or missing-match state, but skip all gates. Preserve the existing runnable coverage calculation. |
| Boundary equality | Pass when the unrounded score equals the minimum. Compare before formatting percentages. |
| Several failures | Identify every failed scope and metric, its minimum, observed score or missing-match state, and matching/assessed counts. |

The explicit missing-match failure applies only to new active scoped rules.
Preserve the overall empty-selection bypass and the existing global count limits, including `min-assessed` on empty results.
Do not apply global count limits again to each scope.
Count limits are not execution resource limits, and this issue does not add scoped count limits.

Use one primary `execution.ExitError`: efficacy failures select `10`, then coverage failures select `11`, then global result-limit failures select `12`.
Apply that precedence across overall and scoped gates, independent of rule order.
A missing match uses its rule's efficacy or coverage category, with an explicit diagnostic that no score was established.
Keep every violation in stable diagnostic order, including count-limit failures when another gate determines the exit code.

Do not join multiple typed exit errors and depend on `errors.As` traversal order.
Configuration, cancellation, execution, serialization, destination, and write errors retain ordinary exit `1` precedence.
Write requested reports before returning a gate error; never wrap a write error with a typed gate error.

## Output and cross-cutting boundaries

Report every selected scope alongside the overall console summary, including passes, bypasses, disabled rules, and missing matches.
Use `internal/log`; silent mode suppresses informational summaries but must retain all failures through the returned error.
Console status filters and diff display settings must not change counters or hide failure diagnostics.
Use fixed format strings and quote scope identifiers to prevent terminal-control or line injection.

Keep legacy JSON, the closed `report-v1.json` schema, and the HTML viewer payload unchanged.
The v1 `assessment` remains the overall percentage projection, not the combined gate decision.
It may say `passed` while a scoped check fails; the process exit and diagnostics describe the complete result.
Explain this in the threshold, assessment, and exit-code references.
Machine-readable scoped results belong at the existing explicit future report-version seam, not extra v1 fields or fabricated reason codes.
Console results satisfy this issue without introducing a new artifact format.

| Layer and canonical incumbent | Required treatment |
| --- | --- |
| CLI and environment: `cmd/unleash.go`, `cmd/internal/flags/flags.go`, Viper | Reuse StringArray binding, aliases, defaults, typed reads, precedence, and early validation. No object flags or manual environment parser. |
| Schema and reference: `docs/docs/schema/configuration.json`, `cmd/schema*_test.go` | Add the array leaf, matching flag type/default, and `scopes: []` in the complete default example. Reuse binding-derived parity; do not create another inventory. |
| Parsing and selection: configuration, gomodule, engine identity, targets, directives, coverage, diff, typeinfo | Keep syntax checks in configuration and grouping in report. Reuse physical identity; preserve eligibility and selection. Threshold rules are exact selectors, not target regexes. |
| Decision and error contract: report, execution, `cmd/changeling/main.go` | Reuse counters, score rules, one decision, wrapped errors, and `errors.As`. No service, exception hierarchy, HTTP error envelope, or new exit category. |
| Serialization: report DTOs, v1 checks, HTML templates and CSP | Preserve wire shapes, escaping, source-free v1 defaults, and closed reasons. Viewer score bands and status mappings are not gate policy. |
| Persistence: `checkDestinations`, `checkJSONV1Destination`, `writeReportFile` | Preserve alias, source/module collision, final-link and nonregular checks, replacement writes, permissions, close and cleanup errors. Preserve fresh empty v1 and unchanged legacy empty behavior. |
| Host execution: workdir, both executors, `internal/process` | Preserve source isolation, rollback, resource admission, timeouts, process-tree cleanup, and cancellation. Rules must never become command fragments or child command arguments. |
| Auth, secrets, and OS exposure | No auth surface, credential, secret read, service, network destination, or new upload. CLI values are visible in process arguments; examples contain only synthetic identifiers. |
| Child environment | Existing executors inherit the environment. A `CHANGELING_*` rule can therefore be visible to target tests; these identifiers must contain no secrets. Do not copy rule payloads into new child variables or dumps. |
| Architecture and workflow | Reuse both architecture models, `scripts/check-design.sh`, Make checks, hooks, and existing CI. No package/dependency addition, baseline allowance, workflow permission, or maintainer-tooling edit. |

The target tests still run with the user's permissions; this design creates no sandbox or new trust boundary.
All new policy and decisions stay local or in existing CI output.

The repository controls in scope are `.architecture/model.json`, `architecture/model.yaml`, `Makefile`, `mise.toml`, `.golangci.yml`, and `.lint/baseline.json`.
Also preserve `.pre-commit-config.yaml`, `.github/workflows/ci.yml`, `scripts/check-design.sh`, `scripts/lint.py`, and `scripts/doc-tools.sh`.
Use the [test standard](test-standard.md) and [contributor verification rules](../CONTRIBUTING.md#verify-the-change).
These controls require no edits for the proposed feature.

## Extension seam and verification boundaries

Represent a rule as package, optional normalized function, metric, and minimum within configuration's existing ownership.
Keep matching and score assessment as small report-local operations over completed data.
A second metric for the same function requires another rule, not a new function-specific key or changes to execution.
A future explicitly versioned report can project these same decisions without recomputing them.
Avoid a generic selector framework, gate registry, policy plugin, database, or new package.

An active scoped minimum must count as an active threshold for future sample/replay/incomplete-run restrictions.
ADRs 0017 and 0020 do not authorize a partial result to establish a package-wide gate.
Do not implement those proposed execution modes here.

Required evidence must cover high overall scores hiding a failing function, multiple scopes, overlap, equality, rounding, both metrics, and simultaneous failures.
Include missing matches on nonempty and empty runs, each status population, disabled rules, dry runs, and unchanged defaults.
Verify root and subdirectory scans, identical function names in different packages, methods, generic receivers, closures, initializers, and `//line` names.
Cover malformed metadata, invalid rules, case preservation, duplicate detection, actual CLI/YAML/environment precedence, and rejection before coverage.

Check schema/default-example parity, silent mode, output filters, all exit precedence combinations, report creation on gate failure, and write-error precedence.
Keep legacy/v1 schema and assessment evidence, including a scoped failure with a passing overall v1 assessment.
Use existing configuration/logger reset helpers, temporary files, direct assertions, and offline schema validation.
Keep shared-state tests serial; use the integration tag for tests that build and run Go programs.
Run targeted race tests for implementation; CI owns full tests, platform coverage, and mutation testing.

## Preflight evidence

`make policy` passed, including syntax, file hygiene, and secret checks on tracked files.
Explicit-file pre-commit hooks also passed for both new files, including secret scanning.
The explicit-path documentation check passed with zero findings, and `git diff --check` passed.
The design JSON was checked for syntax and reviewed against the current model's package, contract, and trust declarations.
The model SHA-256 is `1f8728c06ad5cbf4f3a3363814c2e93b7e645a953d8a077bc442645005d427fb`.
The affected rules are ARCH001 ownership, ARCH002 imports, ARCH003 compatible contracts, and ARCH004 trust boundaries.

`mise exec -- make architecture-design` could not run the checker with the pinned Go 1.26.12 toolchain.
Required modules are missing, and the shared module cache is read-only in this session.
The pinned invocation also reported `net: cannot find package` while resolving dependencies.
A local tool guard rejected a temporary cache override; no override was applied.
The executable design check remains required before implementation; this note does not claim that it passed.
No runtime tests, full suites, or mutation runs were performed during this design-only preflight.

## Non-goals

No runtime implementation in this preflight.
No discovery filters, recursive package patterns, new function naming scheme, status reclassification, score formula change, or early termination.
No scoped count limits, per-scope resource budgets, retries, sampling, replay, shard merge, history comparison, or baseline promotion.
No v1 extension, HTML viewer customization, new persistence format, telemetry, service, upload, publication, pull request, or merge.
No framework, new dependency/package, architecture model change, workflow change, baseline growth, or unrelated cleanup.
