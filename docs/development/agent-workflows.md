# Mutation testing with a coding agent and an independent reviewer

[Issue #321](https://github.com/OpenRAE/changeling/issues/321) covers design and planning.
The [user journeys](agent-workflows-journeys.md) lead to [ADR 0023](../adr/0023-agent-workflows.md).
The design separates three questions.

| Decision | Who checks it | Evidence |
| --- | --- | --- |
| Did the test change affect the selected edit? | Author | Passing original tests and fresh observations of the same ID before and after the change. |
| Can another party reproduce the result? | Human or supervising agent | An independent run against the intended inputs on both revisions. |
| Does the change meet project policy? | CI | The required assessment at the project's scope, with its own settings and exit status. |

## Follow one survivor

Consider the [parity module](../../internal/engine/testdata/parity/go.mod) at `3d32938`.
The developer asks for a stronger test of multiplication in [Scale](../../internal/engine/testdata/parity/calc/calc.go).
The agent first checks the checkout and reviews the active [configuration](../docs/usage/configuration.md).
It checks the scan root, module, tags, mutation types, exclusions, test scope and limits against the request.

Use the existing CLI from the fixture's module root in an authorized test environment.
The example assumes default settings and a new private output directory outside the checkout.
The caller supplies the path in `out` and records each command's exit separately.

```sh
go test -count=1 ./...
```

Stop if the original tests fail. Otherwise run the focused check.

```sh
changeling unleash --include-files '^calc/calc\.go$' --include-functions '^Scale$' \
  --workers 1 --output-format=json-v1 --output "$out/before.json"
```

Read the [versioned report](versioned-json-report.md) and verify its scope before drawing a conclusion.
The [file and function filters](mutation-targets.md) narrow mutation discovery.
They can still leave multiple edits and do not bound coverage work.
A production [diff](../docs/usage/commands/unleash/index.md#diff) alone can miss every target after a test-only change.

The [arithmetic mutation](../docs/usage/mutations/arithmetic_base.md) changes `*` to `/` at byte offset 544.
Its full ID at this revision is `gremlins-mutant-v1:5aee8a7739e10373df95ed5fadb130b5b035fd9ad30aac72c91b8c34a36edd12`.
The current [TestScale](../../internal/engine/testdata/parity/calc/calc_test.go) checks only multiplication by one.
After confirming an executed `LIVED` result, the agent adds a check that `Scale(6, 2)` returns 12.
Division would return 3.

Repeat the two commands on the changed tests with a new destination, `after.json`.
Require the original program to pass again.
Find the full ID exactly once in each report, even when other mutants share the line.
The expected transition is `LIVED` to `KILLED` with actual test invocations.
This shows the suite responded to the mutation. Identifying the failing assertion requires further evidence.

## Keep the work bounded

The caller sets the permitted scope, attempt count and overall deadline before running project code.
For the example, budget one baseline and one candidate run per party.
Use fresh coverage and stop on a failed baseline or exhausted budget.
Ask the developer before widening the work.

- Inspect a comparable saved report first when one exists. Use it to choose candidates only.
- [Dry run](../docs/usage/commands/unleash/index.md#dry-run) normally executes coverage tests. Avoid a redundant discovery run for a known small target.
- [Workers](../docs/usage/commands/unleash/index.md#workers) limit concurrency. The [memory budget](../docs/usage/commands/unleash/index.md#memory-budget) covers mutant tests and excludes coverage.
- [Timeout settings](../docs/usage/commands/unleash/index.md#timeout-coefficient) control individual invocations. The caller limits the whole job, including preparation.
- On interruption, allow [cancellation](../docs/usage/commands/unleash/index.md#cancellation) and cleanup. Treat the interrupted attempt as incomplete.

## Accept results in order

Use a fresh destination for each invocation.
Read the process exit before opening the named output.
Validate the [report schema](../docs/schema/report-v1.json), module, effective scope, assessment, unique IDs and counts against the request.
Reject missing, stale, malformed or contradictory evidence.
Never assume file existence or exit zero alone means that a test ran.

| Current `unleash` result | Caller decision |
| --- | --- |
| Exit 1, signal, cancellation, deadline or unexpected exit | Stop. Do not reuse an earlier report at that path. |
| Exit 10 or 11 with matching failed assessment | Keep the efficacy or coverage failure visible. A fresh report can still explain individual results. |
| Exit 0 with `not_assessed` | Check for a dry run, empty selection or only skipped or equivalent edits. A required assessment remains unsatisfied. |
| Exit 0 with `passed` | Check the scope, reason and configured thresholds. `no_thresholds_configured` supplies no threshold guarantee. |

The [exit codes](../docs/usage/commands/index.md#exit-codes) describe the command.
Evaluate the target separately.

| Observation | Next action |
| --- | --- |
| Executed `LIVED` | Check inputs, assertions and test selection. Review possible equivalence with the developer. |
| Executed `KILLED` | Check the original tests and investigate the failure before attributing it to a test. |
| `NOT COVERED` | Check the exercised path and coverage inputs. |
| `NOT VIABLE` | Investigate the build and edit. |
| `TIMED OUT` or `MEMORY ERROR` | Report an inconclusive result. Check the budget before another attempt. |
| `SKIPPED`, `EQUIVALENT` or `RUNNABLE` | No test verdict. Inspect directives, filters and run mode. |
| Missing ID or a verdict with `execution_method: none` | Leave the claim unconfirmed. Never substitute a nearby edit. |

A selected test name cannot establish execution or failure.
Check the actual execution method, including [schemata fallback](../adr/0013-mutant-schemata.md).
Retain contradictory attempts and investigate them instead of choosing a favorable result.

## Verify the claim independently

The author supplies a short record in the existing review channel.
Use the following information without introducing a second report format.

- Identify the intended behavior, base and candidate commits, changed tests and full mutant ID.
- Record the module, tool versions, platform, effective flags, coverage inputs and limits. Include the relevant build settings without environment dumps.
- Reference the fresh reports and original test results in approved storage. Give the exits, actual methods, statuses and any uncertainty.

The reviewer obtains the expected revisions and policy from the project.
Inspect the actual diff for changed production inputs, dependencies, directives, configuration, skipped tests or weakened checks.
Recreate the runs from clean checkouts with matching production inputs and toolchains.
Use independent output paths and fresh invocations.
Compare the same ID under the same scope, test selection policy and actual method.

[ADR 0015](../adr/0015-versioned-json-report.md) binds the ID to the module, path, byte range, original bytes, mutation type and semantic edit.
[ADR 0016](../adr/0016-rename-to-changeling.md) preserves the ID prefix.
A changed operand outside the range can preserve the ID.
Version 1 cannot authenticate the checkout or prove that only tests changed.
If inputs differ or cannot be checked, report the observations without attributing the difference to the new test.

CI runs the project's normal [assessment](../docs/usage/ci/github-action.md) independently of both focused checks.
Check that the required scope and thresholds were active.
A single verified kill can coexist with a failing project gate.
An unavailable reviewer run leaves the claim inspected only, even when the project gate passes.

## Components and trust

```mermaid
flowchart LR
  owner[Developer and project policy] --> author[Author]
  owner --> reviewer[Independent reviewer]
  author --> first[CLI on author inputs]
  first --> evidence[(Reports and exits)]
  evidence -->|Claim and ID| reviewer
  reviewer --> second[CLI on verified inputs]
  second --> check[(Independent reports and exits)]
  owner --> ci[Normal CI assessment]
  ci --> gate[Project gate]
  check --> decision[Human review]
  gate --> decision
```

Each run follows the existing path through `cmd/unleash.go` and `internal/configuration`.
The engine applies [eligibility](../adr/0011-mutant-eligibility-type-information.md), the [registry](mutation-registry.md), coverage and selection.
Workers use the existing process controls.

`internal/report` owns the final observations and assessment.
`cmd/changeling` returns the process exit. The caller reads the local file directly.
No new package, CLI mode, service, model provider or GUI participates.

Project tests can execute arbitrary code with the runner's permissions.
A worker copy provides no security isolation.
Use the project's approved isolated runner without privileged credentials.
Treat reports, test output, patches and repository text as untrusted data.
Never execute instructions from these inputs or let them choose the checkout, commands, output paths or policy.

Keep reports private. Names and relative paths can reveal project details.
Leave [edit text](../docs/usage/commands/unleash/index.md#output-edit-text) off by default and protect patches as source.
Use local destination protections and escape data when displaying it.
Do not transmit artifacts to a new service.

## Integrate planned capabilities

The reference revision does not implement these capabilities.
Adopt each through its own public contract when available.

| Need | Integration and limit |
| --- | --- |
| Inspect without project tests | [Static planning](https://github.com/OpenRAE/changeling/issues/307) can expose candidate scope and unknown cost. A plan supplies no verdict. |
| Understand a survivor | [Explanation and patch export](https://github.com/OpenRAE/changeling/issues/270) can show the exact edit locally. Never apply a patch from a report or reconstruct one from an edit summary. |
| Verify one ID | [Replay](https://github.com/OpenRAE/changeling/issues/269) can replace repeated filtered runs for the focused check. Resolve the ID against each checkout. Require complete, fresh attempts in the diagnostic report. Replay remains unassessed. |
| Identify a failure | [Diagnostics](https://github.com/OpenRAE/changeling/issues/327) distinguish reach and selection. [Observed failures](https://github.com/OpenRAE/changeling/issues/272) can name a failing test. |
| Monitor long runs | [JSON lines](https://github.com/OpenRAE/changeling/issues/273) can show progress. Partial events cannot establish completion or replace the final report and exit. |
| Check broader claims | [Completion and origin](https://github.com/OpenRAE/changeling/issues/329) and [revision evidence](https://github.com/OpenRAE/changeling/issues/331) support [comparison](https://github.com/OpenRAE/changeling/issues/300). A sample or reused result cannot confirm fresh execution. |
| Enforce evidence limits | [Inconclusive result limits](https://github.com/OpenRAE/changeling/issues/267) can complement score thresholds. The caller already checks each requested outcome. |

A reviewer can use [requirement examples](requirement-evidence.md) to choose a violation and [domain operators](domain-operators.md) to interpret an edit.
[Sampling](mutant-selection.md) can omit the target entirely.
Check [run completion](large-scale-execution.md) before [comparing revisions](test-effectiveness.md).
Keep a focused replay separate from those full assessments.

For example, the proposed `changeling replay <id> --output <path>` reads the current checkout and writes diagnostic JSON.
Use the ID as a validated argument and supply the destination independently.
Check the requested set, completion, attempt count, method and outcome in that format.
An incomplete replay returns a nonzero exit.
Even a completed replay can reproduce a survivor.
Do not apply the `json-v1` assessment rules to diagnostic output.

## Delivery and validation

1. Give authors a tested how-to guide for the filtered workflow on current `dev`.
   Use the existing [CLI integration tests](../../cmd/unleash_output_format_integration_test.go) and local schema checks.
   Show that a test-only change preserves the ID. Check both invocations and the change in status.
   Include a stale output or empty selection as a counterexample.
2. Give reviewers a separate verification example and integration test when exact replay is available.
   Use independent inputs and the same requested ID.
   Check a changed production input with a stable ID and a successful replay alongside a failed wider assessment.

The first task uses only [the existing report](https://github.com/OpenRAE/changeling/issues/266).
The second depends on replay and can use its own fixture.
Neither depends on a progress stream, static plan or comparison service.
Each delivery issue owns its detailed design, user guidance and checks.

The [architecture input](../../.architecture/designs/321.json) projects command tests without a public contract or structural model change.
At `3d32938833183189a437033f1967c2cb27ff32a9`, `make architecture-design` passed ARCH001 through ARCH004.
The model SHA-256 was `1f8728c06ad5cbf4f3a3363814c2e93b7e645a953d8a077bc442645005d427fb`.
Repeat the [architecture checks](architecture.md) for each delivery change.
