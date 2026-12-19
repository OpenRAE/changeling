# Did the tests get better?

These journeys set the scope of [issue #319](https://github.com/OpenRAE/changeling/issues/319).
They describe proposed capabilities.
The [command reference](../docs/usage/commands/unleash/index.md) describes the existing behavior.

## Developer changing only tests

A developer removes a client test that appears to duplicate a parser test.
She compares her change with the approved base commit.
No production line changed.
The old client test was the only test that checked the result at the input limit.

If another test still reaches the comparison, the boundary mutant can now survive.
If no test reaches it, the site loses coverage.
She needs to see these two losses separately, including the original site and the affected test package.
If the old test map is missing, she wants a wider check instead of an empty success.

## Reviewer checking an apparent gain

A reviewer sees higher efficacy in a pull request.
The change adds an ignore directive and narrows the file filter.
He checks the old and new scope, the affected functions and the number of mutants each directive removes.
He needs to distinguish an actual new kill from a smaller denominator.

An equivalence annotation records a review decision.
A reason can help the reviewer evaluate it locally.
The reviewer does not want that text copied into a CI artifact.
A moved operator or a different build can prevent a reliable comparison even when the displayed lines look similar.

## Coding agent repairing a survivor

A coding agent receives the baseline report, target package and a surviving mutant ID.
It adds an assertion for the limit and runs the same scope with the revised tests.
It reports the matching ID, both outcomes and the test change.
A new test that only reaches the site establishes a coverage gain.
A new kill requires a test failure on the mutant.

The agent checks whether other previously detected mutants now survive.
It reports a timeout or failed build separately.
If the ID changes, it cannot substitute a nearby mutant to claim a repair.

## Supervising agent verifying the comparison

A supervising agent receives the expected commits, the reports and the settings used for each run.
It checks that the reports describe those inputs and that both runs completed the requested scope.
It verifies the per-ID changes even when the overall percentage stayed constant.
It repeats a disputed result with clean inputs and checks the actual execution method.

The agent withholds confirmation if a partial run, an old coverage profile or a different toolchain can explain the result.
It distinguishes an observed change between runs from a claim that one specific assertion caused it.

## CI owner protecting a critical package

A CI owner wants to prevent new survivors and lost coverage in the payment package.
The team accepts some existing survivors while it improves the suite.
The job uses an explicit baseline for the expected base revision and the same package scope on both sides.
It gives reviewers a short summary and automation a structured list of changes.

A new regression must fail the requested check.
A missing baseline, empty assessment or incompatible scope must leave it unverified.
The job must show which case occurred.
The team decides when to replace its baseline after review.
A pull request cannot promote its own result.

## Requirements

- Bind evidence to the code, tests, settings and revision that produced it.
- Match the same edit across runs and compare detection separately from reach.
- Use evidence from both revisions when tests change or disappear.
- Show changes to selection, exclusions and annotations alongside outcome changes.
- Keep comparison checks optional, scoped and explicit about uncertainty.
