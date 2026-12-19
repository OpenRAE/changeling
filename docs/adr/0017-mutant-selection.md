# ADR 0017: Separate mutant samples from threshold decisions

Status: Accepted when #315 merges.

[User journeys](../development/mutant-selection-journeys.md) and [design](../development/mutant-selection.md).

## Context

A developer needs quick feedback on a few edits in a change.
A reviewer needs to know which edits the tests missed and which edits the developer left out.
A preference for critical functions can bias the sample.
Even a repeatable sample can miss every survivor.

## Decision

Use an optional count limit on runnable mutants within the existing scope.
Give matches for an optional function preference first choice of places in the sample.
Use the seed and persistent mutant IDs to choose within each group before execution.
The preference changes membership only.
It gives no verdict about risk, equivalence or test quality.

Keep the sample separate from the threshold assessment for the entire requested scope.
Always identify sample mode, even when every runnable mutant fits.
Reject active thresholds with sampling before coverage.
Give the counts and outcomes without score percentages.

Keep the formats of [ADR 0015](0015-versioned-json-report.md) intact.
The [version 1 schema](../docs/schema/report-v1.json) rejects extra fields and has a closed list of assessment reasons.
Use an explicit `json-v2` format for machine consumers that need selection evidence.
Keep the mutant ID contract of [ADR 0016](0016-rename-to-changeling.md).

## Consequences

The caller can repeat the selection without a database or access to previous runs.
The engine must finish discovery before it starts a sampled mutant test.
Ordinary runs keep their existing execution path.
A team that needs a threshold decision must run the agreed scope without sampling.
An omitted edit has no test result and consumes no place in a score denominator.
