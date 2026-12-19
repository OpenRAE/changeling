# ADR 0022: Link reviewed requirement examples to existing mutation reports

Status: Accepted when #320 merges.

[User journeys](../development/requirement-evidence-journeys.md) and [design](../development/requirement-evidence.md).

## Context

A team wants to know whether tests detect a specific violation of a rule.
Several edits at the same location can have different meanings.
Only the team can explain why a particular edit violates its rule.
[ADR 0015](0015-versioned-json-report.md) already gives that edit a stable identifier and records what happened during a run.

## Decision

Keep requirements in their existing system.
Use a versioned local file to associate a requirement identifier and revision with exact mutant identifiers and concrete examples of violations.
A separate offline command reads this file and one existing `json-v1` report for the same module.
It reports each observation and gap under the relevant requirement, with the same interpretation for people and automation.

Keep the mutation registry, test execution, scores and existing report formats unchanged.
A kill provides evidence that the tests responded to the selected edit.
It cannot establish the cause of the failure or prove that the implementation satisfies the requirement.

## Alternatives

- Source annotations would couple external revisions to production files and could change the byte offsets in mutant identifiers.
- A function or line selector would silently include unrelated edits as the code or registry changes.
- A script for each team could join the files, but teams would have to interpret missing and inconclusive results independently.
- Custom patches would need a new validation and execution path. The current journeys only require review of existing edits.

## Consequences

The team can apply a new mapping to a saved run without executing tests again.
It must check the origin of the report and review links when the code or rule changes.
A missing edit remains visible until the team reviews a replacement or changes the run scope.
Some violations have no suitable mutation in the registry.
