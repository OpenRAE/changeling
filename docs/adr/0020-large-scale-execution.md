# ADR 0020: Verify the work before assessing a mutation run

Status: Accepted when #318 merges.

[User journeys](../development/large-scale-execution-journeys.md) and [design](../development/large-scale-execution.md).

## Context

A test change can leave every mutant ID intact and change which mutants survive.
A job can also finish every mutant assigned to it while another job loses all its results.
Neither matching IDs alone nor a successful job proves that the requested assessment is complete.

## Decision

- Keep ordinary execution of the same test scope as the comparison for each optimization.
  Measure preparation and execution separately.
- Keep the existing worker pool and process limits.
  Account for the child processes of preparation within the configured budget.
- Make reuse local and optional.
  Recheck the edit, build, tests, inputs and execution settings before accepting a completed verdict.
  Resume through that same check.
- Let independent CLI invocations divide work by persistent ID.
  Use local report files and the existing CI runner boundary.
  The caller controls any transfer.
- Record completion and the origin of each result in opt-in versioned output.
  Verify the exact set of records before computing scores and thresholds once.

## Consequences

The [build cache](0009-temporary-build-cache.md), test map and verdict cache have different validity rules.
A clean run remains available.
A missing input can cost a rerun.
A rejected part can cost a retry.

Each job repeats preparation, so splitting small runs can increase total work.
There is no scheduler service, shared writable cache or new network destination.
The [outer memory limit](0006-bounded-memory-for-mutation-runs.md) still protects the whole job.
The [version 1 report](0015-versioned-json-report.md) keeps its existing meaning.
