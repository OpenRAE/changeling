# Comparing test effectiveness across revisions

This proposal for [issue #319](https://github.com/OpenRAE/changeling/issues/319) follows the [user journeys](test-effectiveness-journeys.md) and [ADR 0021](../adr/0021-test-effectiveness.md).
The reference revision of `dev` is `7ca7b3b6fd57586745d242379d4a3df726450ffa`.
The [command reference](../docs/usage/commands/unleash/index.md) describes the existing behavior.

## What changed when the score stayed the same?

A developer removes a client test and adds a parser test.
Both runs cover the same two production edits.
The build, production inputs, mutation rules and test scope stay fixed.

| Edit | Base | Current | Evidence |
| --- | --- | --- | --- |
| Boundary in `ParseLimit` | `KILLED` | `LIVED` | The suite lost detection. |
| Negation in `ParseFlag` | `LIVED` | `KILLED` | The suite gained detection. |

Both runs have 50% efficacy and 100% mutant coverage.
A check for new survivors must still fail on the first edit.
If the removed test alone reached that site, the new result is `NOT COVERED`.
That is lost coverage.
The comparison cannot identify the responsible assertion from these results alone.

## Baselines and views

Use a complete report from the expected merge base and a fresh report for the candidate.
A team can also name two explicit revisions for an investigation.
The CI owner selects the trusted base artifact and verifies the expected commits independently of the files.
Pin the commit when choosing a baseline.
A moving branch name or the last successful job can select a different tree.

The proposed `changeling compare <base-report> <current-report>` command reads two local files.
Show the revisions, effective scope, compatibility, denominators and a summary by change category.
List each changed ID with its physical path, range, type, function when known, old and new states and evidence limits.
Group by package and function in the console.
Give automation the same decisions and stable reason codes in a versioned JSON result.

Use existing [target filters](mutation-targets.md) on both runs for a critical package or function.
Keep a package path with a function name because different packages can declare the same name.
Existing absolute thresholds still apply to each run.
A relative check asks which edits lost detection or coverage.
The separate [scoped threshold proposal](https://github.com/OpenRAE/changeling/issues/268) need not block it.

Two files suffice for the review.
The operator can compare successive pairs of retained reports without a database, dashboard or network service.
Keep retention and promotion under the team's existing review process.
The command neither fetches a revision nor replaces its baseline.

## Keep identity and provenance separate

`internal/engine` already computes the [persistent ID](versioned-json-report.md) before execution.
The tuple includes the module, physical module-relative path, byte offsets, original range digest, type and semantic edit.
Keep the [existing ID prefix](../adr/0016-rename-to-changeling.md).
A test edit can preserve the ID.
A changed operand outside the operator range can also preserve it.
A moved operator can receive a new ID.

Record the inputs that produced each report in the proposed [version 2 contract](https://github.com/OpenRAE/changeling/issues/329).
Reuse its completion and result origin fields.
The [version 1 schema](../docs/schema/report-v1.json) rejects extra fields.
Keep existing outputs intact.
Version 1 can show matching records for inspection, but it lacks the provenance for a confirmed comparison.

| Evidence | Rule for a confirmed comparison |
| --- | --- |
| Revision | Identify the actual commit and working tree state. Bind the report to the measured inputs. Verify the expected pair for CI. |
| Production | Match the module and content digests of the production sources and dependencies used by the build. Include build inputs outside the edited range. |
| Tests | Record a separate digest for test sources and tracked test inputs. A change here is expected. Never include it in the mutant ID. |
| Execution | Match tool and rule versions, Go toolchain, platform, build tags, coverage policy and execution settings. Require the same actual method for paired test verdicts. |
| Selection | Match the scan root, filters, exclusions, enabled types and selection policy. Resolve diff references and verify the actual comparison set. |
| Completeness | Require finished, unsampled evidence for the requested scope. Reject a dry run, replay, unfinished run or unmerged part as a baseline. |

Use the same producer settings on both sides.
Test names, dependent test packages and covering sets can change under the same test selection policy.
A selected test list is not proof of execution.
Treat a test verdict with execution method `none` as unknown, even when the status is `LIVED`.
Use fresh results for gated comparisons.
Show reused evidence separately and request a clean run for confirmation.

A known disagreement on repeated runs leaves the outcome unknown.
Confirm a disputed change against the same production inputs before attributing it to a test.

A local working tree can differ from its commit.
Record that difference and the measured content, including relevant untracked files.
For a commit gate, require clean inputs at the expected revisions.
Mark unverifiable external test inputs or an unverified [supplied coverage profile](coverage-profile-input.md) as unknown.
A fresh coverage run avoids dependence on a profile manifest.

If production inputs differ, show observed transitions and inventory changes without attributing them to tests.
Start with a conservative production digest for the module.
For a mixed patch, repeat both suites against the same production tree if a test-only claim matters.
The caller must arrange those runs explicitly.
The comparator never installs code from another revision.

## Decide each transition

Check report structure and compatibility before classification.
Use exact IDs and verify their associated type, physical file and range.
Keep base-only and current-only records separate.
An ID absent after a rename, shift or exclusion gives no verdict on the original edit.

Handle these cases on either side before comparing outcomes.

- Show `EQUIVALENT` as an annotation state, independently of test effectiveness.
- Treat `TIMED OUT`, `MEMORY ERROR` and `NOT VIABLE` as unknown test outcomes and keep their reasons.
- For `SKIPPED` or `RUNNABLE`, identify the selection or execution gap.
- Exclude these cases from confirmed changes and retain all applicable reasons.

| Base | Current | Decision under compatible conditions |
| --- | --- | --- |
| `KILLED` | `LIVED` | New survivor and loss of detection. |
| `LIVED` | `KILLED` | Gain in detection. |
| `KILLED` or `LIVED` | `NOT COVERED` | Loss of coverage. |
| `NOT COVERED` | `LIVED` or `KILLED` | Gain in coverage. Show the current verdict separately. |
| Same conclusive status | Same status | No change. An existing survivor is still visible. |

A newly introduced edit that survives is an added survivor.
Only a previously killed edit that now lives counts against the new-survivor check.
Report both populations explicitly.
Preserve each run's original counts, scores and assessment.
Show how many IDs match, qualify for comparison, remain unknown or occur on only one side.
Never subtract percentages to infer a change in detection.

## Select sites when only tests change

The current [Git diff reader](../../internal/diff/parse.go) limits paths to the scan directory.
[Change extraction](../../internal/diff/diff.go) retains added lines on the new side.
[Discovery](../../internal/engine/engine.go) excludes `_test.go` files.
A deleted test therefore contributes no production line to ordinary `--diff`.

Offer a separate opt-in test impact mode with an explicit base report and a resolved Git base.
Use a full baseline for the requested target.
Record package-qualified top-level test reach by mutant ID and mapping completeness when impact evidence is requested.
Collect it from the original program's [test map](../../internal/coverage/testmap.go) and existing coverage positions.
Keep the physical test file with each test name so a deletion can use the old mapping.

Do not infer reach from version 1 selected names or observed test failures.
A profile alone cannot identify individual tests.

```mermaid
flowchart LR
  base[(Trusted base report)] -->|old reach and outcomes| scope[Union of affected sites]
  diff[Git changes on both sides] --> scope
  current[Current discovery and test map] -->|new reach| scope
  scope -->|selected current IDs| run[Existing mutation execution]
  scope -->|same comparison set| prior[Base records]
  prior --> compare[Compare by ID]
  run --> compare
  compare --> output[Console, JSON and optional checks]
```

1. Inspect both old and new test paths in the module, including deletions and renames.
   Include dependent test packages outside the scan directory when cross-package testing applies.
2. Start with the existing changed production sites.
   Add the union of old and new sites reached by added, changed or removed tests.
   Include all top-level tests from each changed test file, including the owner of a changed subtest.
3. For changed helpers, fixtures, incomplete maps or uncertain ownership, widen both sides to affected packages.
   Use the entire requested target if either revision lacks enough dependency evidence.
   Keep the same package and test policy on both sides.
4. Apply the selection before the engine marks sites outside the diff as skipped.
   Preserve the current coverage classification of sites known only from the old map.
   A remaining observable site without current coverage must appear as `NOT COVERED`.
5. Project the complete baseline onto the same explicit set of sites and record how the set was obtained.
   If either report lacks the required scope, request comparable runs.
   Never treat a missing baseline as an empty map.

This projection is the only allowed difference in selection for the impact comparison.
Keep base and current eligibility and exclusions visible.
The projected result applies only to the named set.
Record the base revision, selected IDs and any widening reason so the comparison can verify its scope.
An ordinary pair of different diffs cannot claim the same scope from matching reference names.

## Explain exclusions before interpreting scores

Reuse `bindDirectives` in the engine.
[Ignore directives](../adr/0009-ignore-mutant-directives.md) remove edits before creation.
[Equivalent annotations](../adr/0008-equivalent-mutant-annotations.md) bind to one eligible edit even when a run disables its type.
Preserve validation, physical positions and the priority of `SKIPPED`.
The active prefix is `//changeling:`.

Collect optional audit evidence before ignoring an enabled eligible candidate.
Show directive kind, physical location, scope, types, reason presence and affected counts.
Report overlapping directives separately and count each affected edit once in totals.
File filters operate before parsing.
Show their settings and changes without claiming to know the contents of excluded files.

Show additions and removals even when an annotation shifts byte offsets.
Do not turn those shifts into inferred ID matches.
Keep reason text local and out of source-free reports.
A recorded reason alone cannot prove reviewer approval.
Preserve current syntax and defaults when adding an optional reason to an ignore.

## Checks and responsibility

Offer independent checks for new survivors and lost coverage.
For directive policy, allow a required ignore reason and a check against growth in exclusions without a reason.
Count unique enabled edits affected by ignores without a reason on each side.
Keep all checks off by default.
Compare the exclusion counts only for compatible audit scopes.
An audit can show changed directives even when production changes prevent a test-only conclusion.

A requested check fails on a confirmed violation.
Without a confirmed violation, missing required evidence leaves the check unverified.
This includes an empty comparison or an unknown outcome that could hide the requested regression.
Both states return exit 1 with distinct machine reasons.
Report unknowns alongside confirmed violations.
A check passes only with sufficient comparable evidence.

For example, a timeout on a previously killed site can hide a new survivor.
An unchanged exclusion outside the agreed test population does not block the comparison.

The comparison command can inspect valid reports without enabling gates.
Reject malformed inputs, unknown versions, duplicate IDs, inconsistent counts and conflicting metadata.
Keep the existing `unleash` threshold exits 10 and 11 unchanged.
Use one decision for console, JSON and the comparison exit.
Report incompatible inputs separately from unknown outcomes on matching IDs.

`cmd` owns the command, settings and explicit input paths.
`internal/diff` owns Git changes and resolved revisions.
Reuse `internal/deps`, `internal/coverage` and `internal/engine` for reach and discovery.
`internal/report` compares immutable records and owns the output.
Use existing Go JSON and schema tooling and the protected local writer.
Treat inputs as bounded data and reject output aliases, links and nonregular destinations.

Do not open paths or execute commands supplied in a report.
Keep source, test output, host paths and environment values out of the comparison.
A digest cannot authenticate a report producer.
CI must protect baseline selection independently of the candidate.

## Delivery and validation

- Extend [run evidence](https://github.com/OpenRAE/changeling/issues/329) with revision and input provenance.
  Verify stable IDs after a test-only edit and unchanged operator bytes after an operand change.
- [Compare reports](https://github.com/OpenRAE/changeling/issues/300) with equal scores that hide opposite transitions.
  Test every decision category, incompatible settings, missing evidence and disabled checks.
- [Test impact](https://github.com/OpenRAE/changeling/issues/301) and [exclusion auditing](https://github.com/OpenRAE/changeling/issues/302) can then proceed independently.
  Compare focused and full results for the same IDs after test additions, edits and removals.
  Include a dependent-only test and a missing map.
  Check overlapping ignores, an equivalent annotation, reason omission and a narrower filter.

Use targeted race tests locally and the existing full and mutation checks in CI.
The [design input](../../.architecture/designs/319.json) checks projected relationships and compatible contracts.
This proposal changes no runtime code, model structure or workflow.
`make architecture-design` passed rules `ARCH001` through `ARCH004` against model SHA-256 `1f8728c06ad5cbf4f3a3363814c2e93b7e645a953d8a077bc442645005d427fb`.
