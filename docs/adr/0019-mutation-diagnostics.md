# ADR 0019: Identify the edit and report the evidence for each attempt

Status: Accepted when #317 merges.

[User journeys](../development/mutation-diagnostics-journeys.md) and [design](../development/mutation-diagnostics.md).

## Context

A surviving edit identifies a difference that the selected tests did not detect.
It cannot tell a reviewer why.
Coverage of the original program, the test command and events from a mutant run answer different questions.
The test names in [version 1](0015-versioned-json-report.md) describe selection.
Its closed schema cannot express all three observations or repeated attempts.

## Decision

Use the persistent ID to find the edit in the current source for both explanation and replay.
Keep the [registry](../development/mutation-registry.md) authoritative for eligibility and the effect of the change.
Treat report input as a request for IDs.
Never execute a patch, command or path from a report.

Offer an opt-in versioned diagnostic report.
Keep reach, selection, observed execution and named failures separate for each attempt.
Preserve the runner's verdict even when it cannot identify a failing test.
Show the actual method, including [schemata fallback](0013-mutant-schemata.md).
Keep targeted replay outside threshold assessment.

## Consequences

The default reports and version 1 contract stay intact.
A consumer can distinguish an unobserved test from a test that failed.
A second attempt costs another execution and can expose inconsistent evidence.
It cannot establish the cause of the inconsistency.

A location alone could select a different edit.
A stored patch could change unrelated code.
A generated explanation cannot recover a missing observation.
The design needs no external service, model or stored test log.
