# Completed results and report order: issue 265

This note defines the design boundary for [issue 265](https://github.com/OpenRAE/go-rae-gremlins/issues/265).
The inspected revision is `31bcb2054fd72c552000c4e3010a1d14f7d2d08e`.
It describes the intended change; this preflight changes no runtime behavior.

## Ownership and lifetime

`report.Results` currently retains `[]mutator.Mutator` from `Engine.execute`.
Each concrete mutant retains its registry, syntax node, parsed file, file set, worker path, coverage selection, and snippets.
`reportStatus` retains these objects again for HTML generation and destination checks.
Report data must stop retaining these execution objects.

Use one concrete completed-result value in `internal/report`, carried by the existing `Results` envelope.
It contains the final `mutator.Status`, `mutator.Type`, adjusted start and end positions, equivalent reason, and existing `mutator.Source` descriptor.
Positions are copied `token.Position` values, with no retained file set.
The descriptor supplies physical file identity and byte offsets independently of optional source text.

The existing `internal/report/internal.Mutation` is the legacy JSON projection; it lacks physical metadata and optional source.
Keep that projection separate from completed data so its wire fields stay stable.
Do not expose mutation methods, callbacks, syntax nodes, worker directories, covering tests, or execution objects through the completed result.
Do not retain snippets or `TestsRun` after their live console output.

`Engine.execute` is the common completion boundary for ordinary execution, placed schemata mutants, and schemata fallback.
Use it to capture successful completions after `mu.logger.Mutant` has produced the existing live status, tests, and diff output.
The existing executor result channel can still carry working mutants transiently.
Workers must finish status updates and rollback before handing them over, as they do now.

Capture no failed executor as a successful completed result.
Keep error joins, cancellation, discovery shutdown, channel draining, and worker waits unchanged.
Dry-run `Runnable`, uncovered, skipped, and equivalent mutants are also completed outcomes for reporting.

Reuse `mutator.Source`; do not add a competing physical-location descriptor or optional capability interface.
Its internal contract must return `File`, `Start`, and `End` even when `Text` is nil.
Update its comments and the tests that currently require a zero descriptor without HTML.
`parsedFile.name` and its token file already supply these values without another read or parse.
Do not use the adjusted filename, global `token.Pos`, or package import path as physical identity.

`Engine.keepSource`, set from the existing HTML destination, remains the source-retention decision.
Retain original text once per reported physical file when HTML needs it; share that immutable backing storage among its result descriptors.
Do not clone an entire file for every mutant, retain a subslice of a larger worker buffer, or mutate shared text after publication.
With HTML disabled, completed results retain metadata and reasons, but no original file text or snippets.

No report may reopen source after execution or use a display filename for filesystem access.
Schemata still needs its collected mutants and placement map during execution; this change does not promise immediate collection of every syntax tree.
The guarantee is that reporting retains no execution graph.

```mermaid
flowchart LR
  discovery[Existing discovery and source metadata] --> workers[Existing executors and rollback]
  workers --> collector[Engine completion collector]
  collector --> live[Existing live logger and optional diff]
  collector --> values[Completed values and optional shared source]
  values --> aggregate[Existing report aggregation]
  aggregate --> json[Existing JSON projection and local writer]
  aggregate --> html[Existing HTML adapter and local writer]
```

## Order and compatibility

Use one report-owned comparison for completed values: physical slash-separated filename, original start byte offset, then numeric `mutator.Type`.
Use the end offset only as a final range tie-breaker.
This orders types without another type registry or dependence on completion order, status, translated labels, or locale.
Physical offsets remain available with HTML disabled and are unaffected by `//line` directives.
The registry permits one mutant of a type at one candidate; never deduplicate different types that share a range.
Report sorting must not reorder scheduling, candidate registration, console lines, or the caller's result slice in place.

JSON keeps the canonical structures in `internal/report/internal/structure.go` and all existing field meanings.
Preserve adjusted display filenames, byte columns, exclusive ends, unknown columns, and the zero endpoint pair.
Keep equivalent reasons, status strings, `omitempty` behavior, counts, scores, elapsed-time formatting, and threshold rules.
In particular, `mutants_total` remains killed plus lived plus not viable.
Empty results still write no artifact; all-skipped or equivalent results still skip threshold assessment.
Elapsed time and actual outcomes can differ between runs; ordering does not promise identical report bytes across real runs.

There is a compatibility edge: JSON currently groups by adjusted display filename.
One physical file can have several display names; several physical files can share one display name.
The compatibility-preserving interpretation keeps these groups.
Within each group, mutations follow the physical comparison above.
File groups follow their earliest physical comparison key, with the display name as a final tie-breaker.
Use ordered groups explicitly; a sorted input followed by unordered map iteration is insufficient.

With ordinary source files, this is physical file, position, and type order.
With shared display names, a whole JSON group cannot also provide a globally ordered physical-file stream.
Changing grouping or filename semantics requires an explicit compatibility decision; this note assumes the existing groups remain.

HTML retains physical grouping, its pinned schema, and deterministic unique IDs.
Reuse the common comparison instead of maintaining an independent sorting policy in `viewerReport`.
For existing valid candidates, the same start has the same end, so the existing HTML range ordering remains equivalent.
Status is an outcome, not mutant identity; it must not determine IDs.

Report IDs remain separate from schemata's binary-local IDs and need not survive source edits.
The HTML file object remains a schema-required map; standard JSON encoding orders its keys.
Its mutant arrays must follow the common comparison.

## Cross-cutting boundaries

| Layer and canonical owner | Required treatment |
| --- | --- |
| Parsing and selection: `Engine.parseFile`, `registry.go`, `specs.go`, `internal/typeinfo`, `targets.go`, coverage, diff, and directives | Preserve syntax checks, eligibility, physical annotation binding, and selection. Do not rediscover candidates or validate mutation types in a second registry. |
| Work isolation: `parsedFile.inWork`, `os.Root`, `workdir`, and `internal/process` | Preserve confined worker access, rollback, process-group cancellation, memory classification, and timeouts. Sorting needs no filesystem resolution or process. Target tests still execute with the user's permissions. |
| CLI, configuration, and environment: `unleashFlags`, `cmd/internal/flags`, Viper, `configuration.Validate`, `typedKeys`, and `boundedKeys` | Keep current bindings and precedence. Add no flag, key, environment variable, URL, or validation branch. Existing output paths remain strings. |
| Configuration schema: `docs/docs/schema/configuration.json` and `cmd/schema*_test.go` | No shape or default changes. Keep this editor schema separate from result data and the HTML payload schema. |
| Source data: `mutator.Source`, `parsedFile.name`, and `Engine.keepSource` | Keep physical metadata independent of optional text. No source reads through display names, new source collection, or absolute host roots in output. |
| HTML validation: `checkSource`, `sourceLines.location`, `viewerName`, and `viewerStatus` in `html.go` | Preserve UTF-8, range bounds, UTF-16 conversion, consistent per-file text, filename collision rejection, and exhaustive status mapping. Metadata without text is insufficient for HTML and must still fail. |
| Payload schema: `internal/report/testdata/mutation-testing-report-schema.json` and `html_test.go` | Keep the pinned schema and offline test validator. Add no runtime schema engine or remote schema lookup. The completed value is internal data, not another wire schema. |
| Browser boundary: `htmlTemplate`, `bootstrapJS`, and `contentPolicy` | Preserve HTML-safe JSON, fixed scripts, hash-based script policy, and blocked network access. Source, reasons, filenames, and module names remain data. |
| Persistence: `checkDestinations`, `sameFile`, `checkReportDestination`, and `writeReportFile` | Use physical metadata and `Results.SourceDir` for source collisions. Preserve checks before writes, link rejection, temporary-file replacement, cleanup errors, and existing modes. HTML is `0600`; JSON is `0666`, before umask. Windows uses inherited ACLs. |
| Error and output boundary: `Engine.Run`, `report.Do`, `reportStatus.assess`, `cmd/unleash.go`, `main`, and `internal/log` | Keep wrapped Go errors and ordinary exit 1 versus threshold exits 10 and 11. Never report partial results as success. Do not dump completed values, source, environment, or child output into errors. Keep console filters and silent mode. |
| Authentication, secrets, argv, and environment exposure | No new authentication, credential, child-process, argument, or environment surface. Source-bearing HTML stays opt-in and local; this issue authorizes no upload or publication. |
| Architecture and workflow | Keep `.architecture/model.json`, `architecture/model.yaml`, `.golangci.yml`, baselines, `go.mod`, `mise.toml`, hooks, and CI policy unchanged. Engine already depends on report; report must not import engine or schemata. |

Keep `newReport` and `reportStatus.assess` as the single metric and threshold policy.
Project completed values through the existing output structures; never serialize the internal `Results` envelope directly.
Keep `viewerStatus` as the external status adapter; do not merge viewer scores into Gremlins scores.
Keep the existing separate JSON and HTML writes and their current failure precedence.

Do not promise a transaction across both files or broaden destination policy as part of this refactor.
The existing [HTML security guidance](html-report-preflight.md) and [endpoint contract](report-end-position-preflight.md) still apply.
For issue 265, this note replaces the endpoint preflight's earlier advice to avoid an ordering promise.

## Extension seam and evidence obligations

The concrete result and common comparison are the seam for another file reporter.
A reporter consumes completed data without widening the execution interface or defining another mutation/status schema.
The optional `Source.Text` and existing `Engine.keepSource` decision cover source needs without a renderer registry or retention framework.
A future source-consuming output can extend that one decision; it must not couple source retention to JSON output or console verbosity.
A new candidate shape supplies its original metadata at discovery, through the existing registry and source descriptor.
It must not require reporter switches on mutation shape.

Use the existing test standard, configuration isolation helpers, `fstest.MapFS`, temporary directories, direct assertions, and `go-cmp`.
Required regression evidence covers reversed worker completion, reversed file insertion, same-position different types, and HTML both enabled and disabled.
Assert file and mutation array order directly; `TestReportToFile` currently sorts both sides with `cmpopts.SortSlices` and hides the defect.
Use fixed elapsed values for byte comparisons, and preserve the existing fixture's field and metric coverage.
Cover `//line` aliases, backward logical positions, two physical files with one display name, subdirectory scans, and unavailable endpoints.
Test that later mutation of a working mutant cannot change the completed scalar values.

Check optional text retention and shared source ownership without timing-dependent garbage-collection assertions.
Keep HTML schema, hostile-text, invalid-source, stable-ID, destination-alias, and source-collision tests effective.
Cover dry runs, every status, empty results, zero denominators, thresholds, executor failures, and cancellation on both execution paths.

Tests that inspect `Pkg`, `CoveringTests`, pointer identity, or worker state must observe the existing executor-dealer test seam.
Do not retain that state in report values just to keep those tests unchanged.
Migrate result-reading helpers and stubs throughout `internal/engine` and `internal/report`; keep execution assertions substantive.
The production consumer in `cmd/unleash.go` already passes the result envelope directly to `report.Do`.
Worker-pool scheduling and schemata diagnostics need no new reporting protocol.

Use targeted race tests for the changed behavior and the existing regression-proof naming convention.
Mutation evidence should exercise ordering and projection assertions where practical; CI owns full tests, coverage, and mutation runs.
Run the existing architecture, policy, lint, and explicit-path documentation checks appropriate to the eventual changes.
Update the output reference in `docs/docs/usage/commands/unleash/index.md` when behavior changes, including the display-group caveat.
Update result contract comments and reporting architecture guidance where their current claims become stale.

## Non-goals

No mutation eligibility, status classification, score, threshold, execution, scheduling, or live-console behavior changes.
No new wire fields, public IDs, configuration, source reads, persistent cache, database, network service, viewer upgrade, or reporting framework.
No duplicate schema, validation hierarchy, error hierarchy, mutation table, or workflow.
No source redaction system, upload, publication, workflow permission change, hook bypass, baseline growth, commit, or merge.
No architecture model change or new ADR is needed: the existing engine-to-report dependency already supports this boundary.

## Pre-code checks

The companion design is `.architecture/designs/265.json`.
Rules ARCH001 through ARCH004 cover package ownership, imports, compatible contracts, and modeled trust boundaries.
The model digest is SHA-256 `1a9183e8776d9ddcdf78c496041d116108d25bcbe256b90f73883f4a8c254eaf`.

`make architecture-design` could not run because the sandbox makes the shared Go build cache read-only.
The executable design check remains required before implementation; this note does not claim that it passed.
No cache override, permission bypass, feature test, full test suite, or mutation run forms part of this preflight.

`make policy`, explicit changed-file pre-commit checks, JSON syntax validation, and `git diff --check` passed.
The explicit-path documentation check passed for this note and the updated endpoint preflight.
