# Versioned JSON report: issue 266

This note defines the design boundary for [issue 266](https://github.com/OpenRAE/go-rae-gremlins/issues/266).
The inspected revision is `0ca00ad174f0d891a71e95743fd58654fb2d07a3`.
It records intended contracts, not implemented behavior or an implementation plan.

## Format and ownership

Keep `--output` as the destination and the current JSON format as the default.
Use `--output-format=json-v1` to select the new format; the default value is `json`.
Use `--output-edit-text` (default false) to include the original range text and its replacement.
Bind these settings as `unleash.output-format` and `unleash.output-edit-text` through the existing `unleashFlags` and `cmd/internal/flags`.

Reject unknown formats before coverage starts.
A nondefault format requires an output path; edit text requires both that path and `json-v1`.
Do not silently ignore these settings.

The new wire object belongs with the canonical report structures in `internal/report/internal/structure.go`.
Keep the legacy structures and their serialized fields unchanged.
The versioned schema belongs in `docs/docs/schema/report-v1.json`.
This is a distinct contract from the configuration schema and the mutation-testing-elements HTML schema.
Use the existing JSON Schema test dependency to validate outputs and documentation examples offline.
Do not add a runtime schema loader, remote reference fetch, or second copy of this schema under testdata.

`report.Completed` remains the concrete, immutable reporting boundary.
Add only the scalar metadata and owned small collections that this contract needs.
`Engine.execute` already collects successful completions after live logging and rollback.
Preserve that ownership and the existing dependency direction: engine imports report; report does not import engine or schemata.
Never serialize `Completed`, `Results`, or a working mutant directly.
Each output uses its explicit wire projection.

This issue extends the [completed-results boundary](completed-results-preflight.md).
Its prohibition on retaining test names is superseded only for the known selection metadata required here.
The prohibitions on retained ASTs, file sets, callbacks, execution objects, worker paths, and covering profiles remain.

## Persistent identity and coordinates

Compute identity from original discovery facts, before execution, for every selected mutant.
This includes dry-run, uncovered, skipped, and equivalent mutants.
Use the validated declared module path from `gomodule.GoModule.Name`.
Normalize the physical filename to a slash-separated path relative to `GoModule.Root`, using `CallingDir` and `Source.File`.
Do not change the scan-relative meaning of `mutator.Source.File`: HTML and worker access already depend on it.

The [type-information mapping](../../internal/engine/engine.go) in `fileFacts` already performs this root conversion.
Check that the result is local and cannot escape the module; never normalize distinct case-sensitive names into one name.

Use a domain-separated SHA-256 digest with a documented identity version, for example `gremlins-mutant-v1:<hex>`.
Its ordered input tuple contains:

- Declared module path and module-relative physical file.
- Original start and exclusive end byte offsets.
- Public mutation type string, not its numeric enum value.
- A digest of the original bytes in that range.
- The canonical semantic edit: kind, replacement token spelling, and ordered return values, as applicable.

Encode a fixed ordered JSON array with `encoding/json`, without indentation or a trailing newline; freeze its representation with golden vectors.
The array is `[domain, module, file, start, end, type, original_digest, edit]`.
The domain is `gremlins-mutant-v1`; the original digest is lowercase SHA-256 hex.
The edit is `[kind, to, values]`, with an empty string for unused `to` and an empty array for unused values.
Its kinds are `replace_token`, `double_negation`, and `add_return`.
Use symbolic edit names, not `token.Token` or `EditKind` integers.

Get edit semantics from the existing registry `spec.edit`; do not recreate the mutation table in the reporter.

`spec.edit` currently covers token replacement, double negation, and extreme return insertion, including fallback candidates.
Unsupported schema placement does not mean that the edit is unknown.
An absent edit for an eligible production mutant is an error, never a sequence-number identity fallback.
Keep edit encoding in engine, where the spec and schemata edit are already available.

Reporting receives the resulting ID, with no new report-to-schemata dependency.
Capture all AST-derived facts before the first mutant of the file reaches a worker, as `runOnFile` already requires.
Reading the shared AST later can race with `Apply`, even if reporting itself runs serially.

The digest must not depend on scan root, absolute checkout path, global `token.Pos`, module version, Git revision, worker order, or test data.
Do not hash the whole module, test map, test files, status, timing, configuration, or formatted source file.
Distinct mutation types and distinct edits at one site must have distinct identities.
Do not use the report array index, HTML viewer ID, schemata build ID, or `GREMLINS_MUTANT` integer.
Schemata IDs remain binary-local execution selectors.

IDs are stable when only tests change, when the same site is selected from another scan root, and when workers finish in another order.
They are not relocation tracking: changes to production offsets, original range bytes, module path, or edit semantics can change the ID.
The digest is an identifier, not encryption or evidence that source text is safe to disclose.
Check duplicate identities as an invariant; do not silently discard a mutant or append a counter.

The new range is physical: one-based line and byte column, zero-based byte offsets, and an exclusive end.
Capture physical positions with `PositionFor(..., false)` while the existing token file is available.
Preserve legacy adjusted display coordinates and zero-endpoint behavior unchanged.
Do not reuse HTML's UTF-16 columns or directive-adjusted `Position` as physical JSON coordinates.
Original text is available during parsing; no report may reopen files after execution to reconstruct coordinates or identity.

Use `NodeToken.owner` and `funcDeclName` for the containing function or `Type.Method` name.
An operator in a nested function literal belongs to its containing declaration, consistent with function selection.
Package-level initializers and function literals without an owning declaration have a null function.
The field is descriptive; it is not an additional input to identity or a new selection language.

## Versioned result semantics

The schema must define these meanings explicitly, including null values and empty arrays:

| Data | Contract |
| --- | --- |
| Format | Required numeric `schema_version: 1`; identity version remains a separate contract. |
| Run scope | Declared module, module-relative scan directory, effective file/function filters, exclusions, mutation types, diff reference, tags, coverage package selection, and requested execution/selection modes. |
| Scope limits | Record the effective selection settings, not the entire Viper map, environment, CLI argv, coverage input path, work directory, or absolute checkout root. A diff reference is a requested filter, not a reproducible snapshot guarantee. |
| Assessment | `passed`, `failed`, or `not_assessed`, with a fixed reason code and configured thresholds. No arbitrary error text. |
| Counts | An explicit count for each `mutator.Status`, including zeros; their sum equals the record count. Do not copy legacy `mutants_total`, which excludes several statuses. |
| Mutant | Persistent ID, type, module-relative physical file and range, nullable function, exact Gremlins status, actual execution method, elapsed time, and known test selection. |
| Execution method | `go_test`, `schemata`, or `none`, based on what actually ran. A schemata fallback is `go_test`, irrespective of the requested mode. |
| Timing | Nonnegative elapsed seconds for the mutant test invocation, including build time on `go_test`; null when no invocation occurred. Exclude queue waits, module copying, apply/rollback, and shared schema preparation. Zero is a possible measured duration. |
| Test selection | A mode (`selected`, `whole_suites`, `not_run`, or `unknown`), actual package scope, and known selected test names. An empty list alone must not claim that no tests ran. |
| Optional edit text | Absent by default. When requested, include only original range text and the replacement operation's text; do not include surrounding snippets, full source, or a unified diff. |

Use existing public mutation and status strings; do not define a second enum hierarchy or use the viewer's lossy status mapping.
Keep array order from `compareCompleted` and sort metadata collections whose source is a map.
Return `[]`, not `null`, for known empty collections.
Schema validation checks types and shapes; direct tests must check count sums, identity uniqueness, range meaning, and assessment consistency.
Console status filters and diff filters do not filter the file report.

Snapshot effective scope before starting workers, from the existing command/configuration owners.
Do not reconstruct requested filters from survivors or completed records; that loses empty-run scope.
Scope describes the selected run, not all mutants in the module or proof of complete coverage.
Avoid raw configuration dumps: configuration values can contain local paths or sensitive project names.

Derive assessment and the returned threshold error from one report-owned decision using existing metric and threshold rules.
Keep efficacy-before-coverage failure precedence and `execution.ExitError` exits 10 and 11.

An ordinary assessed run with no enabled threshold passes; this does not assert a perfect mutation score.
Dry runs, empty selections, and all-skipped/equivalent results are `not_assessed` with distinct fixed reason codes.
Preserve other existing denominator and status rules, including uncovered-only runs.
Write the versioned report before returning a threshold failure, as the current reporting flow does.
File-write failure still takes precedence over a threshold exit.
Do not copy the threshold formulas or infer assessment from scores in the serializer.

For `json-v1`, a successful empty selection must replace an existing destination with a fresh envelope, zero counts, and `mutants: []`.
This requires reaching destination checks and the writer despite `newReport`/`Do`'s current empty-result early return.
Keep the default legacy format's empty behavior, console behavior, and HTML behavior unchanged.

Empty selection is not cancellation, discovery failure, baseline-test failure, type-loading failure, or executor failure.
`runUnleash` must continue to reject partial or cancelled runs before `report.Do`.
Such failures produce no success envelope; an older artifact can remain and callers must check the process exit.
No new failed-run persistence protocol is in scope.

## Execution facts and edit text

The ordinary executor already measures `process.RunBounded`; the schema runner measures its binary invocation.
Carry those measurements and actual execution metadata through `ExecutorResult` to the completed value.
Do not substitute aggregate `Results.Elapsed` or adaptive timeout samples for an individual mutant's duration.
Do not time the whole executor merely because it is convenient.
A schema package with no test binary can pass without an invocation; report method `none` and null timing.

Reuse `selection.plan`, `testRun`, ordinary `testRun`/`fit`, `TestsRun`, and the schema runner's selection at the actual invocation boundary.
These already own fallback for unmapped tests, overlong patterns, integration mode, cross-package tests, and command length.
Record the final package scope, including a module-wide fallback, rather than only the original intended package list.
Names describe the selected invocation, not proof that every test completed: fail-fast, timeouts, memory failures, and compile failures can stop it.

The existing cross-package pattern can select additional names in other packages; do not claim the covering-test list is an exact execution trace.
Do not add test-output parsing, event tracing, or a second selection algorithm to improve this metadata.

Obtain optional edit text from original source and the same semantic edit used for identity.
Describe extreme mutations as insertion of `return ...` before the body, while their reported candidate range remains the function declaration.
Do not imply that replacing that entire range with a return statement reproduces the mutation.
Handle structural `!x` to `!!x` edits without inventing token substitution.

Never call `Apply` on the checkout to obtain text, and never rely on post-execution snippets, which are missing for unexecuted mutants.
Retain only requested edit text, not an entire file per mutant.
HTML can still retain shared full source independently through `Engine.keepSource`; enabling JSON must not enable HTML source retention.

## Cross-cutting gates and canonical owners

| Layer | Required treatment |
| --- | --- |
| CLI/configuration/environment | Reuse Cobra, `unleashFlags`, `flags.Set`, Viper precedence, and `configuration.Get`/`Validate`/`typedKeys`. Check format enum and option combinations centrally, including environment and YAML values. `GREMLINS_UNLEASH_OUTPUT_FORMAT` and `GREMLINS_UNLEASH_OUTPUT_EDIT_TEXT` follow the existing replacer. No manual environment parser. |
| Configuration shape | Update `docs/docs/schema/configuration.json`, the complete example in `docs/docs/usage/configuration.md`, and usage flags together. `cmd/schema*_test.go` compares bound keys, types, defaults, and examples; a flag-only addition fails this contract. The editor schema does not replace runtime validation. |
| Module/source parsing and policy | Keep `gomodule.Init` path validation, `Engine.parseFile`, registry eligibility, `internal/typeinfo`, `Targets`, exclusions, diff, and directives authoritative. Capture metadata from the existing parse; add no second discovery or validation pass. |
| Workdir/process/host | Keep `parsedFile.inWork`/`os.Root`, workdir copying, rollback, `internal/process`, memory budgets, timeouts, and cancellation unchanged. Metadata adds no command, argv value, environment payload, or credential. Target tests continue to execute with user permissions. |
| JSON boundary | Use explicit DTOs and `encoding/json`, preserving escaping. Reject invalid internal ranges/identity data before writing; never stringify arbitrary execution objects. Validate schema fixtures offline with the existing `jsonschema/v6` dependency. |
| HTML boundary | Keep `checkSource`, `sourceLines`, `viewerName`, `viewerStatus`, embedded viewer, HTML-safe JSON, and CSP unchanged. New JSON byte columns and IDs do not redefine the viewer contract. |
| Persistence | Reuse `checkDestinations`, `sameFile`, `checkReportDestination`, and `writeReportFile`. Run checks on the empty path too. Preserve final-link/nonregular rejection, same-directory exclusive temporary files, rename, close checks, and cleanup errors. No direct `os.WriteFile` replacement. |
| Output collisions | Existing source-collision checks protect HTML only. Apply the same physical alias check to the new JSON destination against selected source files before writing. Also reject an existing `.go`, `go.mod`, or `go.sum` destination, including with no mutants, so empty writes cannot erase an input. Do not claim universal protection for every arbitrary output path. |
| Permissions and privacy | Keep legacy JSON's mode unchanged. Write the new format with `0600` before umask, including temporary files, because optional edit text can contain proprietary code. Windows uses inherited ACLs; do not promise POSIX permissions there. Full source, diffs, child output, free-text annotation reasons, and environment values never enter the default record. |
| Error/output boundary | Reuse wrapped Go errors, `errors.Join`, `report.Do`, `reportStatus.assess`, `execution.ExitError`, `main`, and `internal/log`. Errors can identify a key, path, or ID; they must not dump edit text, raw child output, or entire results. Preserve silent mode and console filters. No new exception hierarchy or error envelope. |
| Authentication/services | No new authentication, token, secret read, upload, hosted viewer, network lookup, or provider. JSON is a local artifact; a schema identifier is not permission to fetch it at runtime or publish it elsewhere. |
| Architecture/workflow | Reuse `.architecture/model.json`, `architecture/model.yaml`, `scripts/check-design.sh`, Make targets, hooks, lint ratchet, existing CI, and `.gremlins.yaml`. No package or external dependency is needed. No model expansion, baseline growth, workflow permission, or maintainer-tooling change. |

The existing writer protects the final filename, not every ancestor directory against concurrent replacement.
Do not describe it as a sandbox or promise a transaction across JSON and HTML.
Destination validation occurs before either report write, but a later write can still fail after another report succeeds.

## Extension seam and evidence

The format selector, explicit versioned DTO/schema, and extended `Completed` value are sufficient seams for another format or execution method.
The ID algorithm has its own version so a future edit kind cannot silently change existing identities.
A new mutation kind supplies semantics through its existing spec; it must not require another mutation registry in report.
An execution path supplies facts at the existing executor result boundary, without forcing a new method onto every `mutator.Mutator` stub.
Avoid a renderer registry, plugin interface, telemetry service, generic metadata bag, or persistence layer.

Use the existing Go test standard, configuration isolation helpers, `fstest.MapFS`, temporary directories, direct assertions, and `go-cmp`.
Evidence must cover fixed ID vectors; different edits at one site; different checkouts and scan roots; test-only edits; and changed production range bytes.
Cover physical `//line` independence, Unicode byte columns, extreme functions, structural negation, generic methods, and package-level initializers.
Compare array order directly; sorting both sides can hide the defect.

Exercise both execution paths, schema fallback, no-tests packages, command-length fallback, integration mode, and all selection modes.
Use controlled timing seams or invariant checks; do not assert wall-clock durations with sleeps.
Cover every status, dry-run, threshold pass/failure precedence, all-skipped/equivalent, empty selection, and zero denominators.
Pre-create a stale artifact for the empty-run regression, then validate the replacement against the schema.

Check schema rejection of invalid examples, default omission of sensitive fields, opt-in text on unexecuted mutants, destination aliases, links, and write failures.
Keep legacy JSON fixtures, HTML schema/security tests, failure/cancellation tests, and exit-code tests effective.

The JSON reference is the existing `docs/docs/usage/commands/unleash/index.md#output` section.
Its eventual update must link the new schema, show populated and empty examples, define ID stability limits, and explain assessment and timing.
Validate those examples against the same schema instead of maintaining an unrelated demonstration payload.
Run targeted race regressions and mutation checks where practical; CI owns full test, coverage, platform, and mutation runs.
No behavior test or mutation execution is necessary for this documentation-only preflight.

## Non-goals

No implementation, migration, new mutation, eligibility change, altered selection, execution classification, score, or threshold policy.
No persistent mutant database, history matching after source relocation, incremental cache, Git identity service, or reproducibility guarantee across source changes.
No viewer upgrade, HTML ID migration, legacy JSON schema replacement, report-side source reads, execution tracing, or source-redaction system.
No generic workflow, schema framework, exception hierarchy, runtime schema validator, network destination, publication, commit, or merge.
This note supersedes prior empty-result guidance only for the explicitly selected new JSON format.

## Preflight checks

The companion design is `.architecture/designs/266.json`.
The model digest is SHA-256 `1a9183e8776d9ddcdf78c496041d116108d25bcbe256b90f73883f4a8c254eaf`.
Affected rules are ARCH001 ownership, ARCH002 imports, ARCH003 compatible contracts, and ARCH004 trust boundaries.
No architecture model or baseline changes are needed.

`make architecture-design` could not run: the shared Go build cache is read-only in this environment.
The local hook also rejected a temporary cache override, requiring use of the shared cache.
The executable design check remains required before implementation; this preflight does not claim that it passed.
`make policy` passed.
The explicit-path documentation check and explicit-file pre-commit hooks passed, including secret scanning.
JSON syntax validation and `git diff --check` also passed.
