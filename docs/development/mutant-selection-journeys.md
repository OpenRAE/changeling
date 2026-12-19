# Who needs mutant selection?

These journeys describe the proposed behavior for [issue #315](https://github.com/OpenRAE/changeling/issues/315).
The [command reference](../docs/usage/commands/unleash/index.md) describes the available controls.

## Developer reviewing a change

A developer changed the withdrawal limit and the receipt format.
Before committing, she can afford six mutant tests.
She selects the diff against the base commit and prefers the function that checks the limit.
She wants to see whether a test catches a change from `>` to `>=` at the limit.

If four runnable mutants match the function, she wants all four and two from the other changes.
If ten match, she needs a repeatable choice of six and a clear count of the omissions.
If none match, she checks the function pattern, diff and coverage before trusting the result.
An uncovered check needs a test, even when every selected mutant dies.

## Coding agent improving a test

A coding agent gets the revision, target, enabled mutation types, seed and maximum count from the developer.
It records the selected mutant IDs and finds a survivor at the withdrawal limit.
It adds a test at exactly the limit and repeats the selection with the same settings.
It reports the outcome for the original ID and the test change.

The new test can cover another branch and change the sample.
If the original ID disappears, the agent narrows the target and runs it without the limit.
It reports missing evidence if it cannot find the ID.
A missing mutant, timeout or build failure gives no evidence that the new test killed the mutant.

## Supervising agent checking a claim

A supervising agent receives the patch, run inputs and machine reports.
It checks the revision, scope, policy, seed, counts and selected IDs against an independent run.
It checks the before and after verdicts for the claimed ID.
It can accept evidence for that edit even when the sample says little about the rest of the change.

If the scope differs or the counts disagree, it requests a fresh run with the agreed inputs.
It rejects a claim of full assessment from a sample.
Similar edits and repeated survivors can justify human review for equivalence.
They cannot establish equivalence.

## CI separating feedback from approval

A pull request job takes a small sample of changed code and publishes its results as feedback.
A required job runs the agreed scope without sampling and applies the configured thresholds.
The jobs check command completion and read fresh reports for the expected revision and scope.

An empty diff, a dry run and a sample that fits every runnable mutant must remain distinguishable.
CI must reject sampled evidence for the required job, even when the sample includes every runnable mutant.
If coverage fails or a worker stops with an error, CI rejects an old report at the same path.
A count limit does not promise a completion time.

## Requirements from the journeys

- Keep hard scope filters separate from a preference that can use spare capacity elsewhere.
- Limit runnable mutants and repeat the choice for the same eligible IDs, preferences and seed.
- Show coverage gaps, selection counts and individual outcomes separately.
- Keep sampled feedback separate from threshold decisions, even when the command succeeds.
