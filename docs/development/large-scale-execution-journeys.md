# Who needs a faster mutation run?

These journeys set the scope of [issue #318](https://github.com/OpenRAE/changeling/issues/318).
They describe proposed capabilities.
The [command reference](../docs/usage/commands/unleash/index.md) describes the current controls.

## Developer with a small change

A developer edits a shared parser.
One client package contains the only test that can detect a change at the input boundary.
She selects the changed lines and includes dependent packages.
She wants quick feedback on a laptop with limited memory.

She checks preparation time, the selected tests and the actual execution method.
If a package has an incomplete test map, she expects its whole suite to run.
If the prebuilt binary cannot exercise the same edit, she accepts a slower ordinary run.
A quick result that leaves out the client test would mislead her.

## Coding agent repeating a test repair

A coding agent adds an assertion for one survivor and repeats the run in the same checkout.
The production edit and mutant ID stay the same.
The changed test must run against every affected mutant, including mutants in packages that the test imports.
The agent wants to avoid repeating unrelated work that still has valid results.

It checks which results came from a previous run and which tests ran now.
It makes a clean check if the tests use an external service or if their inputs are uncertain.
When its time expires, it needs to keep completed work without claiming that the run passed.
On the next invocation it expects Changeling to check the current inputs again.

## Supervising agent checking an optimization

A supervising agent receives the revision, effective settings, workload and two sets of results.
It compares the same scope with and without the optimization.
It checks each ID, verdict and actual method, then reviews elapsed time and peak resource use.
It repeats the comparison with empty caches and with populated caches.

A shorter run can result from a missing package, a stale test map or a different timeout.
Equal percentages can hide a changed survivor.
The agent rejects a performance claim if the work differs.
It asks for a clean reproduction of a disagreement before accepting a new result.

## CI owner with a long full run

A CI owner has two runners with fixed time and memory limits.
She gives each job the same revision, build settings and test scope, and a different part number.
She wants the jobs to share the mutant work and produce one assessment.
Each job must account for preparation costs and keep within its own limits.

One job times out after finishing some mutants.
The owner wants to see the completed work and the missing part.
She retries that part and gives the merge command one complete result for each part.
A duplicate retry, a different revision or a missing ID must prevent approval.
The final scores must match the same run on one runner.

## Maintainer investigating resource exhaustion

A maintainer sees a failure before any mutant ran.
He compares the coverage, test mapping and schema build phases with the available memory and temporary disk space.
He needs the phase and the limit that stopped the run.
He reduces concurrency or chooses a smaller scope and checks the new scope explicitly.

A preparation failure gives no mutant verdict.
An individual mutant that exceeds its limit has a distinct result.
If the host kills the entire job, CI must reject any old report at the output path.

## Requirements

- Measure the same work with representative inputs before changing execution.
- Preserve test scope and individual verdicts under selection, reuse and parallel execution.
- Bound child processes during preparation and execution, and stop them on cancellation.
- Resume only verified results and identify unfinished work.
- Assess a split run once, after verifying the complete set of results.
