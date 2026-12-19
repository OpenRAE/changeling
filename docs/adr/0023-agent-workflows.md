# ADR 0023: Use the CLI and independent runs for agent verification

Status: Accepted when #321 merges.

[User journeys](../development/agent-workflows-journeys.md) and [design](../development/agent-workflows.md).

## Context

A coding agent needs fast feedback on a test change.
A reviewer needs to reproduce the claim without relying on the agent's choice of inputs or interpretation.
A project may also require a wider assessment before it accepts the change.
These decisions have different scopes even when all three use the same mutant.

## Decision

Use the same commands, process exits and versioned reports for agents and people.
Keep the caller responsible for permissions, resource limits, revision selection and retention.
Use the [persistent ID](0015-versioned-json-report.md) to identify the edit.
Check the code, tests, settings and actual execution separately.

The author can repeat a focused run and compare the target record.
For independent confirmation, the reviewer obtains the inputs and runs the check again.
CI retains control of the project assessment.
Neither a focused kill nor an agent's summary can satisfy a wider gate.

## Alternatives

- Parsing console text loses distinctions between selection, execution and assessment. It also makes automation depend on wording.
- A separate agent command or report would duplicate target selection and verdict rules.
- A model integration or a Model Context Protocol server would add execution and access controls without improving the evidence.
- A signed summary from the author alone would still leave the choice of inputs and scope unchecked.

## Consequences

The first workflow needs only existing CLI capabilities, worked examples and integration tests.
Exact replay can shorten the feedback cycle when it becomes available.
Independent confirmation costs another run. A reviewer who only inspects artifacts must say so.
Version 1 reports rely on the caller to retain the run context.
No service, new public contract or change to the mutation engine is necessary.
