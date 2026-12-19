# Which faults should Changeling simulate?

These journeys set the scope of [issue #316](https://github.com/OpenRAE/changeling/issues/316).
They describe proposed capabilities.
The [mutation reference](../docs/usage/mutations/index.md) lists the available operators.

## Developer checking a payment rule

A developer reviews a refund handler.
The handler returns early if the caller lacks permission or if the refund exceeds the remaining balance.
The developer wants to know whether the tests would catch a refund after either refusal.

She targets the handler and asks for one missing guard return at a time.
She keeps the existing boundary operator for the comparison with the balance.
She checks the result and the calls to an in-memory ledger for each rejected request.
A test that checks only the response can miss a write.

She expects the condition to run exactly once.
Removing a return that also calls an audit function would change two behaviors.
She wants that case excluded.
The operator cannot infer which users have permission or how to calculate a refund.

## Go maintainer checking cancellation and cleanup

A maintainer passes a cancelled context into a worker that calls a storage adapter.
He wants to find tests that accept a successful response even when the adapter loses the cancellation signal.
He selects the forwarding call and uses a fake adapter that records the context it receives.
The fake checks cancellation immediately, without a sleep or a live service.

On a separate path, he checks that a handle closes on an early exit.
He selects a deferred cleanup and checks the close count after the call returns.
The same test pattern can check a deferred unlock with a local lock and a nonblocking probe.
A timeout alone cannot show which cleanup failed.
If evaluating the receiver acquires the resource, omitting the call would also omit acquisition.

## Coding agent repairing an error test

A coding agent receives the target function, a failing storage fixture and the expected error contract.
The existing test checks the number of records that the function read.
The agent requests a mutation that loses the error while keeping that count.
It checks the reported site and confirms that the mutant survived.

The agent adds a check for the expected error and runs the same operator again.
It supplies the original and new verdicts for the same mutant ID.
If the error branch never ran, it fixes the fixture first.
If the ID disappears, the agent reports the gap.
A build failure cannot show that the new assertion detected the fault.

## Supervising agent reviewing the evidence

A supervising agent receives the two revisions, run settings, test change and structured reports.
It checks the scope, type, physical range and ID against the intended fault.
It repeats the case in an isolated test fixture and checks the actual execution method.
It expects the same edit when the run requests schemata but the operator needs ordinary Go tests.

The agent rejects a claim based on a different edit or a failure to restore the worker copy.
A surviving edit can expose a missing assertion or an equivalent behavior.
The agent asks for the business rule and a concrete example before recommending an equivalence annotation.

## CI maintaining a stable assessment

A team enables one new operator for the affected package in a pull request job.
It compares the structured results with the expected sites in a known fixture.
The existing job keeps its operator set, report keys and thresholds.
The team checks that its report reader supports the new type before enabling it.

CI distinguishes an empty selection, uncovered code, a failed build, a timeout and a test failure.
It checks the command result and the current report together.
If type information is incomplete, a run with no matching sites cannot establish that the tests cover the fault.
A cancelled job must leave the checkout intact and cannot supply successful evidence.

## What these journeys require

- Offer explicit, repeatable edits for a guard return, an error result, a forwarded context and a deferred call.
- Use resolved Go types and bindings to distinguish supported sites from lookalikes.
- Keep one observable fault per mutant and preserve unrelated evaluation.
- Give reviewers the exact site, edit identity, execution method and outcome.
- Let the project supply the domain rule, fixtures and assertions.
