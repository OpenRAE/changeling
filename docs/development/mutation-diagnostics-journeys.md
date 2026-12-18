# What does a mutant result tell me?

These journeys define the needs behind [issue #317](https://github.com/OpenRAE/changeling/issues/317).
They describe proposed capabilities.
The [command reference](../docs/usage/commands/unleash/index.md) describes the current behavior.

## Developer investigating a survivor

A developer sees a surviving mutant in a withdrawal check.
She gives the local checkout and the mutant ID to Changeling.
She wants to see the function, the original expression and the change from `amount >= limit` to `amount > limit`.
The two comparisons differ at equality.
The product rule determines which result is correct.

She looks for a test that uses exactly the limit and checks the decision.
The test map shows which tests reached the check in the original code.
The run evidence tells her which tests started against the mutant.
Neither tells her which values a test used.
If the site lacks coverage, she first adds a case that reaches it.

She exports a local patch for review without running project tests or changing the checkout.
If the edit no longer matches, she needs a clear failure before any patch appears.

## Reviewer deciding whether a result is credible

A reviewer receives a claim that a surviving change is equivalent.
He checks the exact edit and the input constraints against the product rule.
If equality is impossible, he asks for the invariant that excludes it.
Repeated survival alone cannot justify an equivalence annotation.

Another result reports a timeout.
He repeats the same mutant with fixed inputs and compares ordinary execution with a requested schemata run.
If both attempts used ordinary tests, he has no comparison between methods.
If outcomes vary, he checks the unchanged tests and the environment before attributing the difference to the edit.

## Coding agent checking a repair

A coding agent receives a versioned report and the revision that produced it.
It selects the survivors, reproduces one result and adds the missing boundary assertion.
It replays the same ID with the new tests.
It reports the two outcomes and the failing package and test when the runner observed them.

A package can fail before any named test fails.
The agent leaves the name unknown in that case.
If a production edit moved one of the requested sites, the agent lists the unresolved target.
It cannot substitute the nearest operator or claim that all survivors were checked.

## Supervising agent verifying the result

A supervising agent receives the test change, source revision, target ID and run settings.
It checks that the original code passes the new test.
It independently repeats the mutant and checks the actual method, scope and observed failure.
If a different test failed, it asks for evidence that the new assertion detected the fault.

A build failure, an interrupted worker and a missing report each leave the repair unverified.
The agent needs to distinguish those cases from a test failure.
It keeps source and test output local unless the project permits disclosure.

## CI routing failures

A CI job reads structured results and the command exit status.
It sends uncovered code to the test author and invalid edits to the operator maintainer.
For an exhausted memory limit or an interrupted runner, it gives the maintainer the observed failure category.
The job does not need raw child output or a generated explanation.

The job rejects stale output, an unsupported report version and an empty replay as evidence of detection.
It keeps the required full assessment separate from a targeted diagnostic run.
A successful replay of one mutant cannot approve the whole change.

## Requirements

- Match the exact current edit before explanation, patch export or replay.
- Separate a rule's effect, test evidence and verdict from possible causes.
- Keep the actual method and outcome of each attempt, including fallbacks.
- Make missing or incomplete evidence explicit and keep diagnostic results separate from quality gates.
