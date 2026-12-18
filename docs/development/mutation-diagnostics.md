# Evidence for a mutation result

This proposal for [issue #317](https://github.com/OpenRAE/changeling/issues/317) follows the [user journeys](mutation-diagnostics-journeys.md) and [ADR 0019](../adr/0019-mutation-diagnostics.md).
The reference revision of `dev` is `7ca7b3b6fd57586745d242379d4a3df726450ffa`.
The [command reference](../docs/usage/commands/unleash/index.md) describes the available behavior.

## A decision a reviewer can check

Suppose a mutant changes `amount >= limit` to `amount > limit`.
The comparisons differ at equality.
A test named `TestLimit` reached the comparison in the original code.
The runner selected that test and observed it start against the mutant.
The mutant survived.

The developer now has a specific question.
Does a test supply exactly the limit and check the required decision?
A name and a coverage block cannot answer that question.
After adding an assertion, the developer checks that the original passes and replays the same ID.
A failure of the new test on the mutant supports the repair.
A failure of another test needs investigation.

## Proposed command surfaces

| Task | Proposed interface | Result |
| --- | --- | --- |
| Inspect one site | `changeling explain <id>` with optional `--patch <path>` | Local explanation and optional unified diff. No project tests. |
| Diagnose an assessment | `changeling unleash --output-format=diagnostics-v1 --output <path>` | Evidence for the requested scope. The existing threshold decision still applies. |
| Verify a repair | `changeling replay <id>` or `changeling replay --survivors <report>` | Current results for the requested edits only. Optional `--output <path>` writes diagnostic JSON. |
| Check instability | Single-ID replay with `--repeat <count>` or `--compare-schemata` | Ordered attempts for one edit. No combined score. |

Use Cobra in `cmd` and the existing configuration validation for shared settings.
Validate the effective options before project tests.
Keep target IDs, report inputs and patch destinations explicit per invocation.
Reject conflicting selectors, invalid counts and unsupported output combinations.
An explanation can load packages and types.
Unlike [dry run](../docs/usage/commands/unleash/index.md#dry-run), it skips coverage, test mapping and mutant execution.

## Resolve the current edit once

```mermaid
flowchart LR
  request[ID or local survivor report] -->|validated IDs| resolve[Engine discovery]
  checkout[(Current module)] -->|source and type facts| resolve
  resolve -->|one verified edit| explain[Rule explanation and local patch]
  resolve -->|verified target set| run[Existing bounded workers]
  coverage[Coverage and optional test map] --> run
  run -->|verdict and observations| results[Completed values]
  results --> output[Console and local diagnostic report]
```

Batch replay accepts a local [`json-v1`](versioned-json-report.md) report.
Extract only `LIVED` IDs for the current module.
Validate version, module, record structure, unique IDs and consistency before use.
Bound input size and reject malformed, duplicate or empty requests.
Never use a report to set flags, select a checkout, open source paths or supply executable edits.
A previous report can identify candidates but cannot prove that the current tests ran.

Share the source walk, [targets](mutation-targets.md), [type facts](../adr/0011-mutant-eligibility-type-information.md), directives and [registry](mutation-registry.md) with ordinary discovery.
Separate identity resolution from the coverage decision.
Resolve against the caller's current scope and enabled types.
Respect exclusions and ignored sites.
Report a filtered target when that distinction is known.
A bare ID that no longer matches cannot distinguish a moved edit from a removed one.

Recompute [persistent IDs](../adr/0015-versioned-json-report.md) from original physical ranges and semantic edits.
Require exactly one match per requested ID before dispatching any mutant.
Reject stale, ambiguous or inconsistent targets and identify the unresolved IDs.
Never fall back to the nearest line or another mutation type.
Hold only the requested candidates and keep ordinary discovery streaming.

Recheck source consistency before export or execution.
The ID does not cover the whole function, dependencies, tests or toolchain.
Record the revision and run inputs alongside the report when comparing runs.

## Explain the edit without executing it

Show the module-relative physical file, byte range, nullable function, mutation type, ID and local before and after text.
Describe the behavior that changes using the spec's operation.
Use a literal description if the rule gives no stronger explanation.
A claim about the application's intended behavior belongs to the reviewer.

Use the same reversible syntax edit in memory for patch export.
The [version 1 edit text](versioned-json-preflight.md#execution-facts-and-edit-text) describes an operation.
For example, an extreme mutant inserts a return inside a function whose recorded range spans the declaration.
Replacing the entire declaration with the return would produce the wrong patch.

Reuse `go-udiff` for an uncolored unified diff against the original bytes with local module-relative names.
The current console diff discards headers and uses snippets.
Keep unrelated bytes intact and verify that the patch produces the intended syntax change.
Restore the syntax tree on every path.
Never call `Apply` on the checkout.

## Separate the observations

| Evidence | Owner and meaning | Limit |
| --- | --- | --- |
| Reach | `internal/coverage.TestMap` and `internal/engine` give package and top-level test names whose original profiles cover the site. | Only where mapping exists. A shared setup can execute the block. A coverage profile alone cannot name tests. |
| Selection | `selection.plan`, ordinary `testRun` after `fit`, and the schema executor give the final packages and test filter. | An unmapped package can force whole suites. A name pattern can also match tests in other packages. |
| Execution | Runner events identify tests observed starting and their terminal events when available. | Fail-fast, cancellation, cached results and truncated events can leave incomplete evidence. A start does not imply completion. |
| Failure | A named test failure in a killed attempt identifies an observed failing package and test. | A package failure alone gives no test name. Multiple failures do not establish which assertion first detected the edit. |

Keep mapping optional under `--test-selection`.
Use the existing profile and test map union for coverage.
Do not start a mapping run merely to write diagnostics.
Show unavailable mapping in integration mode and partial evidence when only some packages have maps.
An empty list with complete evidence differs from unknown evidence.

Label the planned tests as selected in the console.
The current `not caught by` wording can imply that all of them ran.

Use an explicit option for test observation in diagnostic mode.
Use `go test -json` for ordinary execution.
For prebuilt binaries, use `-test.v=test2json` with the Go toolchain's `test2json` converter.
Avoid parsing human-readable failure lines for test names.
Preserve the test process's own exit, signal, cancellation and memory accounting under `process.RunBounded`.
A converter exit cannot stand in for the test binary's exit.

Feed decoded output to the existing marker checks and account for structured build failures.
Keep the existing build, setup and signal checks effective when the output encoding changes.
Verify parity before enabling either path.

Read events incrementally and discard output payloads after classification.
Use package-qualified top-level names, bound the observations and mark truncation.
Omit dynamic subtest suffixes because they can contain input values.
A named failure needs a test-level failure event for that invocation.
Package failures, build events and arbitrary text that resembles a test name do not qualify.
Treat malformed, ambiguous or incomplete events as insufficient evidence.

Never infer a failure from the last test that started.
If the runner loses the information necessary for a verdict, fail the run.

## Evidence contract and replay

Use the existing `--output` destination and a separate versioned schema for `diagnostics-v1`.
The [version 1 report](../docs/schema/report-v1.json) rejects additional fields.
Reusing its selection list for observed execution would change its meaning.
Keep legacy JSON, `json-v1`, HTML and their defaults intact.

Reuse the versioned scope, identity, status and execution fields in `internal/report`.
Record the operation, effective scope, completion state, assessment state and one entry per mutant ID.
Reserve optional observation fields in the initial schema.
Omitted observations mean unknown.
Group the requested method, actual method, duration, outcome and evidence by attempt.
Keep repeat order within each ID and physical order across IDs.

Pass owned values through `ExecutorResult` and `report.Completed`.
Keep syntax trees, profiles, callbacks and raw output out of those values.
No report code imports the engine or reads source files.

Replay uses the current tests and fresh coverage.
Preserve target status rules, test selection, worker copies, rollback and process limits.
Apply the ID restriction before schema preparation and ordinary execution.

Do not count unavailable, skipped, equivalent or uncovered targets as successful executions.
Show the reason for each unexecuted target.
If any requested ID has no invocation, return an incomplete replay with a nonzero exit.
Keep the available evidence and identify missing executions.

A repeat requests a bounded positive number of fresh attempts.
Keep the scope and test settings fixed and flag disagreements without a majority vote.
Disable test result reuse for the comparison.
Run a method comparison once with schemata off and once with it requested.
Record a fallback to `go_test` explicitly.
Two ordinary invocations leave the comparison inconclusive.

A schema package with no tests can report `LIVED` with method `none`.
It gives no evidence that a test ran.

Replay always reports `not_assessed` and no scores.
It cannot satisfy configured thresholds or contribute attempts to a full run's totals.
Command success means the requested diagnostic work finished.
CI must inspect the individual outcomes.

Normal assessments retain threshold exits 10 and 11.
An incomplete replay or command error returns 1.
An incomplete replay lists unexecuted IDs in its diagnostic report.
Cancellation or an infrastructure failure produces no successful report.
Consumers must check the exit and fresh output together.

## Choose the next check

| Observation | Next check |
| --- | --- |
| `NOT COVERED` | Exercise the branch and verify the profile matches the build. |
| `SKIPPED`, `RUNNABLE` or no invocation | Check the diff, build scope, dry run and presence of tests. |
| `LIVED` after execution | Check inputs and assertions. Review possible equivalence against an invariant before using an [annotation](../adr/0008-equivalent-mutant-annotations.md). |
| `KILLED` | Inspect an observed failure and rerun the original test. A kill alone cannot identify its cause. |
| `NOT VIABLE` | Check the build or setup failure and the edit's eligibility. |
| `TIMED OUT` or `MEMORY ERROR` | Check the limit and repeat under comparable conditions. Neither outcome proves a test detected the edit. |
| Inconsistent outcomes | Repeat the unmodified tests. Check nondeterminism, environment and actual methods before attributing flakiness. |
| Unexpected signal, worker, tool or restoration error | Reject the assessment. Inspect the local command error and repair the execution environment. |

## Local data and validation

Use the operator's permissions and existing worker confinement.
A worker copy does not sandbox project tests.
Treat reports, paths, names and process output as untrusted input.
Escape names for their destination and keep child output, source and host paths out of diagnostic JSON.

Protect patch files as source.
Reuse destination validation and atomic replacement with mode `0600` before umask.
Reject links, nonregular files and aliases of inputs, source, module files or other outputs.

- Verify ID matching after test-only changes, shifted source and a batch with one stale ID.
  Check that explanation runs no tests and that an exported patch reproduces only the intended change.
- Compare mapped, selected and observed names with shared names, fail-fast, whole suites, subtests and no tests.
  Verify classification with and without observation, including build errors, signals and malformed events.
- Test ordinary execution, actual schema placement and fallback on the same fixtures.
  Check that disagreement remains visible and that replay cannot pass an assessment.
- Validate examples offline with the existing JSON Schema library.
  Check source omission, destination collisions, cancellation and stale reports.
  Run targeted race tests locally and the full and mutation checks in CI.

## Delivery

Resolution of IDs against current source supports [explanation](https://github.com/OpenRAE/changeling/issues/270) and [replay](https://github.com/OpenRAE/changeling/issues/269).
The diagnostic report can proceed independently.
It supports replay and [observed failures](https://github.com/OpenRAE/changeling/issues/272).
[Repeated attempts](https://github.com/OpenRAE/changeling/issues/271) require replay.
Neither a progress stream nor a new editor, agent service or history store is necessary.

The [design input](../../.architecture/designs/317.json) checks projected relationships and compatible contracts.
No runtime code, model structure or trust boundary changes here.
`make architecture-design` passed rules `ARCH001` through `ARCH004` against model SHA-256 `1f8728c06ad5cbf4f3a3363814c2e93b7e645a953d8a077bc442645005d427fb`.
