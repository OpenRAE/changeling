# ADR 0021: Compare the same edits under compatible conditions

Status: Accepted when #319 merges.

[User journeys](../development/test-effectiveness-journeys.md) and [design](../development/test-effectiveness.md).

## Context

A team can remove the only test that detects an edit without changing a production line.
A higher score can also result from excluding a survivor.
The [persistent ID](0015-versioned-json-report.md) identifies an edit.
It cannot establish which test suite, build or selection produced a result.

## Decision

- Keep the existing ID across test changes.
  Record revision, production inputs, test inputs, effective scope and completion separately.
- Compare two explicit local reports by exact ID.
  Require compatible evidence for a confirmed change.
  Keep unmatched edits, changes to exclusions and unknown outcomes visible.
- For test changes, use the union of sites reached on either revision.
  Widen the selection when a test map cannot establish the affected sites.
  Preserve the existing `--diff` behavior.
- Keep relative checks optional and separate from the existing score thresholds.
  Never promote a baseline automatically.

## Consequences

An offline comparison needs no checkout, credentials or history service.
The caller supplies trustworthy reports for the expected revisions.
A team can retain several reports under its existing artifact policy.

An edit that moves to another byte offset can appear as a removal and an addition.
A location or a similar expression can suggest a match to a reviewer.
Neither can support a gate.
A conservative comparison can require a wider run or leave a change unverified.
