# User journeys for requirement-driven mutation testing

[Issue #320](https://github.com/OpenRAE/changeling/issues/320) asks what a mutation run can tell a team about one stated behavior.
These journeys describe proposed behavior.
They start with a rule from the [parity fixture](../../internal/engine/testdata/parity/calc/calc.go).
For equal arguments, `Below` must return false.

## A requirement owner chooses a violation

The owner wants to know whether a regression at equality would escape the tests.
They identify the rule and its revision in the team's specification.
With a developer, they review the edits Changeling offers for `Below`.
Changing `<` to `<=` makes `Below(2, 2)` return true.
They record the exact edit and this example against the rule.

A different edit at the same location needs its own justification.
If no available edit represents the violation, the owner records the gap.
They can revise the rule or request a new mutation separately.

## A developer checks a test change

The developer starts with passing tests for unequal arguments and a reviewed link to the equality edit.
They run the tests against the mutant and find that it survives.
They add the equality assertion from [TestBelow](../../internal/engine/testdata/parity/calc/calc_test.go) and repeat the run against the same production code.
They can now show which edit the tests detect and compare the two runs.

If the original tests fail, the developer fixes the baseline first.
If the site lacks coverage, they check the exercised path before changing assertions.
A build failure or timeout needs investigation before they can draw a conclusion about detection.

## A coding agent proposes a test

The agent takes the reviewed example, the run report and the matching checkout.
It locates the surviving edit, adds a focused test and returns the test change with fresh evidence.
It identifies the test scope and distinguishes tests selected for a run from tests known to have failed.

If the edit has moved or dropped out of the run, the agent reports the missing link.
It asks for review of a replacement instead of choosing a nearby edit.
It leaves the requirement, exclusions and score thresholds alone.

## A supervising agent reviews the claim

The supervisor compares the specification revision, reviewed examples, code changes and run artifacts.
It checks each linked edit, including any gaps, against the intended behavior.
If one edit was killed and another survived, it reports both and directs attention to the surviving case.

The supervisor rejects a claim of full compliance based on kills.
A test can fail for a different reason, and the examples may omit other ways to violate the rule.
A change to the surrounding code also warrants review, even when the edit identifier stays the same.

## CI publishes reproducible observations

CI takes a pinned checkout, the reviewed links and the team's usual Go test settings.
It saves a fresh mutation report, the run settings and the outcome for each requirement revision.
A downstream job can find missing evidence without scraping terminal output or changing the team's mutation score policy.

CI keeps a failed score check visible even when the run produced usable observations.
It rejects stale artifacts after cancellation and reports malformed inputs as errors.
It keeps private specification text and source excerpts out of shared logs.

## What these journeys require

- Keep the existing specification authoritative and record a reviewed example for each exact mutation.
- Distinguish an absent example, a missing result and a test outcome for a linked edit.
- Give people and automation the same observations and enough context to repeat the run.
- Keep claims about test sensitivity separate from decisions about requirement satisfaction.
