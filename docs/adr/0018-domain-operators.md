# ADR 0018: Keep domain operators in the Go registry

Status: Accepted when #316 merges.

[User journeys](../development/domain-operator-journeys.md) and [design](../development/domain-operators.md).

## Context

A test can miss a write after a refusal, a lost error, a lost cancellation signal or a missing cleanup.
The project knows what should happen in each case.
Go syntax and types can identify a small edit that tests that expectation.

Today the engine also uses the edit for the schemata build to compute the persistent mutant ID.
A missing edit stops discovery before the engine can use ordinary Go tests.

## Decision

- Add opt-in built-in specs for reusable Go faults.
  Project tests supply the business expectation.
  Keep executable rules out of project configuration.
- Require positive type evidence for these new specs.
  [ADR 0011](0011-mutant-eligibility-type-information.md) continues to govern missing facts for existing operators.
- Let the spec describe one reversible change to the original syntax tree and give its canonical meaning.
  Use that meaning for identity and optional edit text.
  Derive a schemata candidate only when the build supports that change.
- Use ordinary isolated Go tests for the first four edits under the fallback rule of [ADR 0013](0013-mutant-schemata.md).
  Preserve the identities and existing output of [ADR 0015](0015-versioned-json-report.md) for existing selections.

## Consequences

The engine can identify an edit without a new schemata rewrite.
Each new type needs reviewed eligibility, examples, public metadata, report support and tests.
A package with missing type facts can yield fewer candidates.
A rule that depends on a role hierarchy or a pricing policy still needs project tests.

A configuration language or loaded plugin would require a second way to validate and run edits.
The four cases share the registry, type load and worker lifecycle.
None needs a project code loader or another trust boundary.
