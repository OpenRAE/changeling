# Large mutation runs with limited resources

This proposal for [issue #318](https://github.com/OpenRAE/changeling/issues/318) follows the [user journeys](large-scale-execution-journeys.md) and [ADR 0020](../adr/0020-large-scale-execution.md).
The reference revision of `dev` is `7ca7b3b6fd57586745d242379d4a3df726450ffa`.
The [command reference](../docs/usage/commands/unleash/index.md) describes the current controls.

## Where time goes

The [Changeling workflow](../../.github/workflows/changeling.yml) gives the mutation job 30 minutes.
It uses a 10G outer limit and sets a 4G mutant budget for the full run.
The [repository configuration](../../.changeling.yaml) enables schemata.

| GitHub Actions workload | Mutation step on 2026-12-18, UTC | Elapsed |
| --- | --- | --- |
| [Full repository at the reference revision](https://github.com/OpenRAE/changeling/actions/runs/50406378951/job/155521591187) | 23:00:15 to 23:10:39 | 624 s |
| [Changed lines, PR #323](https://github.com/OpenRAE/changeling/actions/runs/50407609663/job/155525683058) | 23:08:23 to 23:09:19 | 56 s |
| [Changed lines, PR #325](https://github.com/OpenRAE/changeling/actions/runs/50409008488/job/155530416182) | 23:18:19 to 23:19:25 | 66 s |
| [Changed lines, PR #328](https://github.com/OpenRAE/changeling/actions/runs/50410640789/job/155535940313) | 23:29:47 to 23:30:30 | 43 s |

The three pull requests changed documentation and architecture inputs only.
The step times exclude checkout and the CLI build.
They include preparation and cleanup.
The full run fits this runner.
The other runs show that a diff without changed Go lines can still cost tens of seconds.
These observations cannot identify the slowest phase or predict a speedup.

[ADR 0009](../adr/0009-temporary-build-cache.md) records 12.2 s versus 1.0 s for one small package with different build caches.
The [test map implementation](../../internal/coverage/testmap.go) records about 400 ms per Go invocation versus 8 ms per prebuilt test invocation.
Those historical examples justify separating cache and build costs in measurements.
They do not justify adding workers everywhere.

## Measure comparable work

Use the existing [discovery benchmarks](../../internal/engine/engine_bench_test.go) for local costs.
Add whole-run comparisons in CI with the proposed `make benchmark` target.
Repeat each comparison on the same runner class with fixed revisions, Go versions, settings and limits.
Separate cold and warm build, test map and verdict caches.
Report the spread across repetitions.

| Workload | Comparison and decision |
| --- | --- |
| Small module and an empty or one-line diff | Measure startup, coverage, type loading, discovery and copies. Prefer one job if preparation dominates. |
| Many packages, tests and mutants | Compare ordinary execution, test selection and schemata separately. Measure map construction, schema builds, placement, fallback and time waiting for workers. |
| Shared library with a dependent-only kill | Keep the dependent test in both runs. Check whole-suite fallback with an incomplete map. |
| Test-only repair and dependency change | Compare clean, warm and resumed runs. Check which packages rerun and whether the same IDs change verdict. |
| Full run with two jobs | Compare elapsed time to the last result plus merge time, total runner time and the cost of a retry. |

Record wall time by phase, peak memory, temporary disk use and child process count.
Discovery and execution can overlap.
Do not add overlapping durations or treat the sum of invocation times as elapsed time.
Record the actual method and effective limits alongside per-ID differences.
Treat missing work or a changed verdict as a correctness investigation before claiming a gain.

## Keep the execution path small

```mermaid
flowchart LR
  inputs[Current module and settings] --> prep[Coverage, type facts and optional map]
  prep --> discover[Engine discovery and eligibility]
  discover -->|assigned IDs| selectWork[Validate prior results]
  cache[(Private local results)] --> selectWork
  selectWork -->|miss| workers[Existing workers and bounded processes]
  workers -->|completed verdicts| cache
  workers --> results[Completed values]
  selectWork -->|verified hit| results
  results -->|one run| report[Report and assessment]
  results -->|split run| parts[(Local part files)]
  parts --> merge[Check membership and compatibility]
  merge -->|complete set| report
```

`cmd` validates settings and owns the run context.
Use the existing flag bindings, configuration validation and schema.
Keep new controls opt-in.
Reject invalid part numbers, nonpositive durations and incompatible options before coverage.
A caller can request a clean run, local reuse, a run duration or one numbered part.
A separate merge command reads explicit local part files without running project code.

`internal/engine` keeps the registry, directives, [target filters](mutation-targets.md), diff and coverage rules.
Keep ordinary discovery streaming.
Reuse the existing module copy for each worker and restore each edit before accepting its result.
[Mutant schemata](../adr/0013-mutant-schemata.md) collects candidates before building test binaries.
Exclude unassigned work before schema preparation.
Keep an edit on the ordinary path if placement cannot preserve its behavior.

### Parallel work and resource limits

The [worker pool](../../internal/engine/workerpool/workerpool.go) limits active executors.
The [memory plan](../../internal/engine/memory.go) also limits concurrent test processes.
For a known coverage peak, each slot gets twice that peak up to the budget.
An unknown peak consumes the budget in one slot.
For example, a 1 GiB budget and a 200 MiB peak permit two 400 MiB slots even with eight workers.

Today the [coverage command](../../internal/coverage/coverage.go) measures the peak without enforcing the mutant budget.
Test mapping and schema compilation also use commands outside that limit.
Pass the configured budget through the existing preparation options.
Start with one preparation command tree at a time where its cost is unknown.
Reserve capacity before starting concurrent trees and release it after process cleanup.

Keep `internal/process.RunBounded` in the packages that launch commands.
Its 50 ms sampling can overshoot.
The coverage peak measures the largest process, while the watchdog checks the process tree.
Document Unix resident memory and Windows job accounting separately.
The [outer Linux budget](memory-budget.md) covers the CLI, Go tools and descendants, including work outside the watchdog.

Stop on a preparation limit or failed resource monitor and name the phase.
Never convert that failure into a mutant result.
Keep per-mutant timeouts and memory errors distinct from a run deadline.
Adaptive timeout samples belong to the current execution method and run.
A reused duration must never train the timeout plan.

### Preserve test scope

Use the original program's coverage and the optional test map union.
Keep final selection in `selection.plan` and the executor's command-length checks.
Use whole suites for incomplete maps, missing covering tests or oversized patterns.
A long package list can widen execution to the module.
Integration mode already runs the module and ignores test selection.

For cross-package testing, retain the dependent packages even when their tests alone detect an edit.
Today cross-package testing disables schemata.
Keep that fallback until the same edit can run in every required binary.
Compare against ordinary tests with the same package scope.
A reported fallback gives no evidence of prebuilt execution.

## Repeat work only when needed

| Store | Validity and use |
| --- | --- |
| Go build cache | Preserve `GOCACHE` and the existing temporary default. Compiled dependencies alone give no test verdict. |
| [Test map](../../internal/coverage/testmapcache.go) | Recheck map scope, binary build ID and tracked inputs. Offer refresh and bypass for the selected checkout. Rebuild or run whole suites when uncertain. |
| Proposed local verdict cache | Reuse only a completed `KILLED` or `LIVED` invocation with matching evidence. Never import a report as a trusted cache. |

Keep reuse off by default.
Limit it to deterministic workloads whose inputs the caller can account for.
A clean check bypasses both verdict and test map reuse and runs fresh tests.
It can still use the Go build cache.
The first implementation can invalidate a whole affected package instead of tracking individual assertions.

Recompute discovery, coverage and the current test plan.
Use the [persistent ID](versioned-json-report.md) to identify the edit.
Also check the tool and rule versions, platform, Go toolchain, build tags, source, transitive dependencies and tests.
Include the final package and test selection, method, execution settings and applicable resource limits.
If the method or inputs cannot be verified before a hit, execute the mutant.

A test-only change can invalidate a result without moving the edit.
For a shared parser, a changed client test invalidates the parser results that use that client.
Recompute the dependent package set so a newly added client test cannot escape validation.

A matching ID and build ID alone cannot establish that the tests saw the same inputs.
Check tracked files and environment inputs for the actual invocation.
A map of baseline tests can miss inputs read only by a mutant.
Clocks, services, subprocess reads and files outside the module can escape test logs.
Use clean execution for such workloads.

A previously observed failing test can run first if it still belongs to the current selection.
A pass requires the remaining tests before a survivor verdict.
If the split would change test semantics, use the normal invocation.
Never reuse inconclusive results, dry runs, missing invocations or failed restoration attempts.

Keep versioned cache entries private and outside the checkout.
Save a result atomically after execution and successful rollback.
Use existing cache and report file patterns.
A stale, corrupt or incompatible entry costs a rerun.
Avoid shared writers across jobs and never store source, child output or raw environment values.
Keep input hashes local and show reason codes for hits and misses without disclosing values.

## Resume after interruption

Set an optional deadline on the whole run, including preparation.
On expiry or cancellation, stop submission, cancel process trees, drain worker results and clean up copies.
Keep only completed entries.
The next invocation discovers the current scope again and applies normal reuse checks.
Do not resume from a worker index, a schema binary number or a saved syntax tree.

A handled interruption leaves the run incomplete and returns failure.
Show the reason and completed count.
If discovery stopped early, the remaining count is unknown.
A hard kill can prevent any final write.
CI must check the command outcome and require a fresh artifact for this invocation.

## Split work without a service

Use separate CLI invocations in local processes or CI jobs.
The caller supplies the same immutable checkout and inputs, a common run identifier and distinct part numbers.
Each job repeats preparation and discovery.
Use one job when this duplication outweighs the saved test time.
A hosted scheduler or shared build service would introduce transport and trust requirements without measured benefit here.

Assign every discovered ID to exactly one part by a versioned deterministic function of the persistent ID and part count.
Include uncovered, skipped and equivalent records once so that the denominators survive the split.
Execute only assigned runnable mutants.
Neither worker order nor local schema IDs affect membership.
An empty part still supplies a completion record.

Each part records its number, part count, partition rule, run identifier and compatible input fingerprint.
Bind the revision and source contents, test and dependency inputs, toolchain, effective scope, resolved diff base, execution policy and thresholds.
Include a count and digest of the complete ordered inventory of IDs and discovery statuses before partitioning.
Record the selection policy and observed resource limits.
Use stable input settings for compatibility checks.
Elapsed times, worker order and local paths can differ across jobs.

Keep original discovery status with each assigned ID.
Keep actual execution evidence separate from requested settings.

The merge command checks the following before assessment.

1. Require one complete part for every number in the same run.
2. Reject incompatible inputs, mixed versions, duplicate IDs, wrong assignments or impossible status transitions.
3. Reconstruct the discovery inventory from the union and verify its count and digest against every part.
4. Sort completed records in the usual physical order.
5. Compute counts, scores and threshold decisions once in `internal/report`.

For example, one part has nine kills and the other has one survivor and two uncovered sites.
The combined efficacy is 9/10 and mutant coverage is 10/12.
Averaging the two efficacy percentages would give 50% instead of 90%.
A missing second part leaves both scores unassessed.
Supply exactly one successful retry for that part with the same inputs.

## Evidence and compatibility

Use the opt-in [`json-v2` proposal](https://github.com/OpenRAE/changeling/blob/3ab142639555bc6c22bb836dbad33eba6af2ce2a/docs/development/mutant-selection.md) from #315 for completion and result origin.
Coordinate one schema with [sampling](https://github.com/OpenRAE/changeling/issues/308).
Neither feature needs the other to execute.
The existing [version 1 schema](../docs/schema/report-v1.json) rejects extra fields.
Keep legacy JSON, version 1 and HTML unchanged for existing commands.
Reject output combinations that cannot express the requested evidence before execution.

Scope, completion and assessment answer different questions.
A complete run can have inconclusive mutant outcomes.
A part can finish its assignment without qualifying for assessment.
A sample, diagnostic replay or dry run cannot stand in for a complete executable part.
Reject these combinations for the first split implementation.

Distinguish a fresh invocation from a reused result and from a site without an invocation.
Report the original method separately for a hit and omit current timing.
Never invent a status for unfinished work.
A complete part returns success for its assigned work only.
Parts and interrupted runs have no scores or threshold pass.

A complete merge preserves the normal empty-run rules, score formulas and threshold exits 10 and 11.
Invalid inputs or incomplete merges return failure.

Treat part files as bounded data from the same trusted CI run.
A digest checks consistency but cannot authenticate a producer.
Do not follow input paths or execute commands from a report.
Reuse protected local destinations and atomic replacement.
Check the run identifier against the expected CI invocation before trusting the merged file.

The operator owns artifact transport.
No mechanism sends project material to a new service.

## Delivery and proof

- Establish repeatable [measurements](https://github.com/OpenRAE/changeling/issues/285) and [verdict comparisons](https://github.com/OpenRAE/changeling/issues/281) independently.
  Extend the existing [schemata parity fixture](../../internal/engine/schemata_integration_test.go) and dependent-package cases.
- Bound [preparation](https://github.com/OpenRAE/changeling/issues/278) and add [test map controls](https://github.com/OpenRAE/changeling/issues/279) independently.
  Check one worker, cancellation, a preparation limit and incomplete maps.
- Define completion and origin before [local reuse](https://github.com/OpenRAE/changeling/issues/304) and [split execution](https://github.com/OpenRAE/changeling/issues/309).
  Compare clean and warm runs after test, dependency and input changes.
  Compare a merged pair with one unsplit run and reject missing, duplicate and incompatible inputs.
- Build [resume](https://github.com/OpenRAE/changeling/issues/305) on reuse.
  Interrupt during discovery and execution, change an input and compare the resumed result with a clean run.

The measurements determine whether to prioritize fewer copies, coverage indexing, less parsing, parallel map builds or cross-package schemata in issues #286 through #290.
A watch loop, a static planner and a remote cache are unnecessary for these journeys.
Use targeted race tests locally and the existing full and mutation checks in CI.

The [design input](../../.architecture/designs/318.json) checks projected relationships and compatible contracts.
This proposal changes no runtime code, model structure or workflow.
`make architecture-design` passed rules `ARCH001` through `ARCH004` against model SHA-256 `1f8728c06ad5cbf4f3a3363814c2e93b7e645a953d8a077bc442645005d427fb`.
