# User journeys for agents that use mutation testing

[Issue #321](https://github.com/OpenRAE/changeling/issues/321) starts with a developer who wants stronger tests for multiplication.
In the [parity fixture](../../internal/engine/testdata/parity/calc/calc.go), `Scale(a, b)` returns `a * b`.
[TestScale](../../internal/engine/testdata/parity/calc/calc_test.go) checks only `Scale(2, 1)`.
Both multiplication and division give 2 for those inputs.

## A developer delegates a test change

The developer names the revision, the function, the required behavior and the limits on time and resources.
They authorize a test change and identify where the agent may run project code.
They expect a focused assertion, evidence for the same edit before and after the change, and the normal CI result.

If the behavior is unclear, the developer resolves it before the agent writes an assertion.
If project tests cannot run in the available environment, they request a review of existing results only.

## A coding agent investigates one survivor

The agent checks the module, enabled mutations and scope of a saved run against the request.
It finds a surviving change from multiplication to division and confirms that a test process ran.
It checks the source and sees why the existing example misses the change.
For `Scale(6, 2)`, the requirement gives 12 and the mutant gives 3.

The agent confirms the original tests pass and reproduces the survivor.
It adds the assertion for 12, checks the unmodified program again and looks up the same mutant in a fresh run.
It returns the test change, the exact identifier and both observations.
The agent leaves production code, exclusions and score thresholds alone.

If the identifier disappears, the agent checks the scope and source instead of choosing another mutant.
If time expires or the test never runs, the agent reports what remains unknown.
If the edit still survives, the agent examines the selected tests before spending another attempt.

## A supervising agent verifies the claim

The supervisor takes the developer's scope and the proposed change.
It checks the diff for changes outside tests and obtains the two revisions independently.
It runs the original tests and checks the requested edit on both revisions in clean environments.
It compares its observations with the claim and reports disagreements to the developer.

A different production input, an unexpected method or a missing result prevents confirmation.
If the new tests already fail on the original program, a failure on the mutant proves nothing about the fix.
If the supervisor cannot rerun the tests, it labels its review as inspection only.

## CI checks the whole change

CI takes the candidate revision and the project's required settings from its trusted job definition.
It runs the normal assessment even when the supervisor confirms the focused example.
It preserves the exit status and fresh report so a reviewer can check the scope and any failed threshold.

CI rejects a stale file after cancellation and flags an empty selection when the job requires an assessment.
A kill in `Scale` cannot excuse a lost check in another function.
The developer can accept the new test and still see why the wider job failed.

## Requirements from the journeys

- Bound the work before running code and give the caller a way to stop.
- Identify each target exactly and distinguish a missing observation from a test result.
- Keep enough information for a second party to reproduce a claim without trusting the first party's instructions.
- Report the focused result and the project gate separately.
