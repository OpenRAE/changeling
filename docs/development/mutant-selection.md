# Selecting mutants for a limited run

This proposal serves the [four user journeys](mutant-selection-journeys.md) for [issue #315](https://github.com/OpenRAE/changeling/issues/315).
[ADR 0017](../adr/0017-mutant-selection.md) records the decision.
The reference revision of `dev` is `7ca7b3b6fd57586745d242379d4a3df726450ffa`.
The new options below describe future work.

## What the caller controls

The developer sets a hard scope with the existing directory, [file and function filters](mutation-targets.md), exclusions, diff and mutation types.
For example, a diff can restrict testing to changed lines.
A preference for the withdrawal check then leaves room for other changes.
A function filter alone would discard those other changes.

| Proposed input to `unleash` | Meaning |
| --- | --- |
| `--sample-size` | Maximum number of runnable mutant IDs. Zero disables sampling and is the default. Reject negative values. |
| `--sample-seed` | Nonnegative integer. Use zero by default for a repeatable choice. |
| `--prefer-functions` | Optional, repeatable Go regular expression. Any match gives priority. |
| `--output-format=json-v2` | Request selection evidence at the existing `--output` destination. |

Use the same names under `unleash` in the configuration schema and the existing `CHANGELING_UNLEASH_*` bindings.
Reuse the command's flag binding, Viper checks and function expression compiler.
Apply the name rules of [`--include-functions`](../docs/usage/commands/unleash/index.md#include-functions), including methods and closures.
An edit without a named owner stays in the ordinary group.
A valid pattern with zero matches gives the usual sample and a visible zero match count.

Validate effective settings before coverage, including settings from a file or the environment.
Reject malformed expressions.
Require a positive limit for preferences or a nonzero seed.
Reject sampling with active thresholds or HTML.

For a sample with file output, require `json-v2`.
Keep edit text exclusive to `json-v1`.
Require a destination for `json-v2`.
Console feedback alone needs no file.
Existing commands with no new settings keep their defaults.

## Where the choice happens

```mermaid
flowchart LR
  settings[CLI and configuration] -->|validated settings| engine[Engine discovery]
  module[(Local Go module)] -->|code and test inputs| coverage[Coverage and type facts]
  coverage --> engine
  engine -->|runnable IDs and owners| sample[Sample in engine]
  engine -->|other statuses| report[Report]
  sample -->|selected mutants| run[Ordinary or schemata execution]
  sample -->|selection facts| report
  run -->|completed values| report
  report --> console[Console and exit status]
  report --> file[(Local JSON report)]
```

The diagram shows sample mode.
The operator and target tests retain their existing permissions.
Selection adds no external service, persistent cache or transfer of source.
Treat preference expressions as public settings, quote diagnostics and keep expressions out of generated shell commands.

1. `cmd/unleash.go` passes the validated settings into `internal/engine` with the run inputs.
   Keep the existing coverage, [supplied profile](coverage-profile-input.md) and type checks.
   A dry run can still execute coverage tests.
2. `Engine.runOnFile` and `findMutations` keep the [registry](mutation-registry.md), target, directive and status rules.
   Only `Runnable` mutants enter the sample.
   Preserve `Skipped` for changes outside the diff or code that coverage cannot observe.
   Preserve `Equivalent` and `NotCovered` separately.
   Disabled, ignored and ineligible edits never enter the population.
3. Rank preferred IDs before other IDs.
   Within each group, sort by a versioned SHA-256 digest of the seed and persistent ID.
   Break ties by ID.
   Take the first IDs up to the limit across both groups.
   Use the Go standard library and fix the input encoding with test vectors.
   Keep the rank separate from the [persistent ID](versioned-json-report.md).
   Reject duplicate identities.
4. Finish the choice before `executeTests` dispatches work or `prepareSchemata` builds binaries.
   Keep only the best candidates up to the limit as discovery proceeds.
   Release rejected candidates and their syntax trees when no selected edit needs them.
   Avoid an allocation based solely on a user limit.
   Leave the existing streaming path for ordinary runs without sampling.
5. Give both execution methods the same membership.
   Preserve [schemata fallback](../adr/0013-mutant-schemata.md), worker cancellation, process limits and rollback.
   `--test-selection` still chooses tests for each mutant.
   Neither scheduling nor verdicts change membership.
   A timeout consumes its place.
6. Pass selection facts with `report.Results` and keep `report.Completed` free of engine objects.
   Keep physical report ordering independent of rank.
   `internal/report` owns the console summary, wire format and assessment decision.

## What the evidence means

Report the effective scope, policy version, limit, seed, preference expressions and preferred count among eligible IDs.
Show the eligible, selected and omitted counts, and the selected IDs with their preference group and outcomes.
Keep all non-runnable discovery records and the existing per-status counts.
Omissions belong to selection metadata only.
For a fixed scope, the following counts must agree.

- Discovered = skipped + equivalent + uncovered + eligible.
- Eligible = selected + omitted.
- Selected = killed + lived + timed out + memory errors + nonviable on a completed execution.
- On a dry run, selected IDs stay runnable and the number of mutant tests is zero.

For example, suppose ten mutants are runnable and four of them match the preference.
A limit of six selects those four and two others.
Four kills, one survivor and one timeout account for six selected mutants.
Four remain untested by choice.
Two additional uncovered mutants bring the discovery count to twelve.
Only five mutants have a killed or lived verdict.

Label console output as sampled and give the counts even for an empty selection.
The opt-in version 2 JSON schema retains the [version 1 facts](versioned-json-report.md) and distinguishes full scope from sample mode.
Record dry run and empty population separately from that mode.
A sample always reports `not_assessed` with a sample reason and null scores.

Exit zero indicates successful feedback only.
Do not issue the threshold exits 10 or 11 for a sample.
For unsampled runs preserve the existing score formulas, assessment reasons and exit codes.
Full scope means the requested scope, which can itself be a diff or one function.

Reuse destination checks and atomic replacement with mode `0600` before umask, including for empty results.
Keep source, test output, host paths and free-text directive reasons out of selection evidence.
Reject inconsistent counts or records before writing.
A configuration, discovery, execution or output error, or cancellation, fails the command.
Consumers must check completion and bind fresh output to the checkout revision themselves.
An old report can survive a failure.

## Why these signals suffice

| Alternative | Decision and limit |
| --- | --- |
| Take the first discoveries or stop at a deadline | File order and machine speed would influence membership. A count limits mutant work only. Coverage, builds and test duration vary. [Issue #305](https://github.com/OpenRAE/changeling/issues/305) covers deadlines. |
| Infer risk from coverage or frequency of edits | Coverage shows reachability. The caller knows which function is critical. Identical names can match in several packages. Narrow the path when necessary. |
| Rank operators by severity | Existing type controls and [Descartes](../adr/0012-descartes-extreme-mutation.md) express the fault of interest. A boundary change can matter more than a whole missing body. Neither has a universal weight. |
| Drop trivial or similar edits | Retain [eligibility checks](../adr/0011-mutant-eligibility-type-information.md) and existing rejection of identical returns. Similar edits can require different assertions. A reviewed [equivalence annotation](../adr/0008-equivalent-mutant-annotations.md) records a claim. A heuristic cannot prove equivalent behavior. [Ignore directives](../adr/0009-ignore-mutant-directives.md) remove edits explicitly. |
| Learn from survivors or prefer cheap tests | A test change can invalidate a verdict without changing the ID. Invocation times omit shared preparation costs. Neither input justifies a quality score, a predictive model or a history store. |

The seed repeats a choice for the same policy, eligible IDs and preference matches.
A test change can change coverage, and a production edit can move byte offsets and change IDs.
Compare the selected IDs before drawing conclusions about a survivor.
A sample cannot guarantee a particular operator, a representative score or a new defect.
Exact replay, result reuse and splitting a run across jobs remain separate work.

## How to verify the design

- Compare selection with a complete discovery on a small fixture containing all discovery statuses.
  Vary discovery order, worker count and execution method with the same seed.
  Check exact IDs, limit boundaries and dry-run parity.
- Exercise no matches, excess matches and spare capacity with changed methods, closures and an excluded file.
  Confirm that an uncovered preferred edit never consumes a place.
- Check the console and validate reports offline with the existing JSON Schema library.
  Cover empty inputs, incompatible settings, cancellation and stale output.
  Compare unsampled results and threshold exits with the current contracts.
- Measure retained memory and time to first test on a large fixture with a small limit.
  Check that omitted mutants never reach a build or executor.
  Use targeted race tests locally and the existing CI tests and mutation checks.

## Delivery and architecture review

[Issue #308](https://github.com/OpenRAE/changeling/issues/308) owns the seeded sample and its reporting contract.
Define the preference fields in the initial schema with an empty list and zero matches for ordinary samples.
The function preference extends that choice and evidence in a second change.
Each change owns its detailed design, checks, command experience and usage documentation.
Neither needs a new package, model edge or dependency on a planning, history or agent service.

The [design input](../../.architecture/designs/315.json) checks projected relationships and compatible contracts.
No runtime change accompanies this proposal.
`make architecture-design` passed rules `ARCH001` through `ARCH004` against model SHA-256 `1f8728c06ad5cbf4f3a3363814c2e93b7e645a953d8a077bc442645005d427fb`.
