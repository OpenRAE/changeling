# Result limit boundaries for issue #267

This design covers [issue #267](https://github.com/OpenRAE/changeling/issues/267).
The inspected revision is `5c88c58462084cf2c5e37cda001a69eb8cefecbe`.
It defines intended behavior, not an implementation sequence or a claim that the feature exists.
No new package, dependency, architecture model, or ADR is needed.
The companion design is [267.json](../../.architecture/designs/267.json).

## Policy and ownership

Keep the decision in `internal/report`, after execution and aggregation.
Extend the existing `assessmentDecision` and `decideAssessment` boundary; do not create a second gate in the command or a renderer.
Use the counters from `reportMutationStatus`, derived from immutable `report.Completed` values.
Do not count console lines, HTML viewer statuses, or legacy `mutants_total`.
Those representations lose information or omit statuses.

An assessed mutant means exactly `KILLED` or `LIVED` for this policy.
It does not mean that every selected test completed, or that the tests establish correctness.
Count `TIMED OUT`, `MEMORY ERROR`, and `NOT VIABLE` separately.
Do not count them as kills, survivors, or assessed mutants.
Keep `NOT COVERED`, `SKIPPED`, `EQUIVALENT`, and `RUNNABLE` outside the assessed count.
Preserve execution classification, including schemata fallback and packages without a test invocation.

Use these integer settings through the existing flag table and configuration owner:

| Flag | Configuration key | Default and permitted values |
| --- | --- | --- |
| `--max-timeouts` | `unleash.threshold.max-timeouts` | `-1` disables; `0` or greater is an inclusive maximum. |
| `--max-memory-errors` | `unleash.threshold.max-memory-errors` | `-1` disables; `0` or greater is an inclusive maximum. |
| `--max-not-viable` | `unleash.threshold.max-not-viable` | `-1` disables; `0` or greater is an inclusive maximum. |
| `--min-assessed` | `unleash.threshold.min-assessed` | `0` disables; positive values are an inclusive minimum. |

The sentinel avoids a second presence API around Viper and preserves an explicit maximum of zero.
Reject maximum values below `-1` and minimum values below zero.
Reject malformed, fractional, nonfinite, and overflowing values before conversion can turn them into a permitted count.
Reuse `typedKeys`, `boundedKeys`, and `invalidValue` in `configuration.Validate`.

Inspect raw numeric range as needed: `checkInt` currently accepts native wide integers and integral floats without proving they fit `int`.
The existing `checkNotNegative` message says zero selects a default; it cannot describe these maxima.
Keep any necessary validation helper in configuration and reuse standard numeric parsing.
Do not add another configuration parser or broaden this issue into a general conversion rewrite.

Viper precedence remains changed flag, environment, file, then bound default; programmatic test overrides retain their existing priority.
For example, `CHANGELING_UNLEASH_THRESHOLD_MAX_TIMEOUTS=0` enables the zero-timeout maximum.
Do not derive that environment name directly from the shorter CLI flag.
Do not add manual environment reads or inspect only `Flag.Changed`.
Keep the flat CLI normalization separate from the nested YAML shape.

## Decision and failure contract

| Condition | Required behavior |
| --- | --- |
| Dry run, including empty selection | Skip all score and count gates. Continue to validate configuration and output settings. |
| Completed normal run | Evaluate each enabled count gate against the whole selected result set. Equality passes. |
| Empty selection | Apply `min-assessed` to zero, despite `Do`'s current early return. Maximum counts are zero. |
| Only skipped or equivalent | Preserve the percentage bypass; apply the minimum to zero. |
| Only uncovered or inconclusive outcomes | Apply all enabled count gates and preserve existing percentage rules and zero scores. |
| Zero killed plus lived | Show explicitly that no mutants were assessed, even if no gate fails. Do not equate this with a gate bypass. |
| Several failed count limits | Identify every failed limit, with its configured bound and observed count, in a fixed order. |
| Gate failure with reports requested | Write reports through the existing path before returning the gate error. |
| Cancellation or infrastructure failure | Keep `runUnleash`'s rejection before `report.Do`; never assess partial results as a complete run. |

Preserve the score formulas and the existing conditions for percentage assessment.
In particular, an uncovered-only run can still fail a percentage threshold.
Do not turn every zero-assessed run into a new unconditional failure.
With all new settings at their defaults, exit behavior and file formats remain unchanged.
An information message can make the absence of assessed mutants clear without changing numeric scores.
Dry-run and empty-selection explanations must remain distinguishable.

Use one new category in `internal/execution` for count-limit failure, with exit code `12`.
Reuse `execution.ExitError`, wrapping, and `main`'s `errors.As` handling.
Preserve efficacy exit `10` before coverage exit `11`; use `12` when no percentage gate has failed.
Still include all failed count limits in the error diagnostics when a percentage gate determines the exit code.
Keep one primary typed exit error; do not rely on traversal order among several joined typed errors.
Use wrapped or joined ordinary details for the remaining failures.

Configuration, cancellation, execution, serialization, and write errors retain exit `1` and take precedence over gate failures.
Do not join a write error with a typed gate error: `main` would select the gate's code.

## Report compatibility

The closed [json-v1 schema](../docs/schema/report-v1.json) cannot express a count-limit failure or an additional assessment reason.
[ADR 0017](../adr/0017-mutant-selection.md) also requires preserving that format.
Keep its assessment as the existing percentage-threshold projection of the single decision.
Do not set a fabricated percentage failure reason when only a count limit fails.
The process status is authoritative for the complete gate result; a v1 `passed` assessment describes only the percentage policy.
Document this distinction in the assessment reference and exit-code guidance when implementing the feature.

Version 1 already contains all status counts from which `killed + lived` can be derived.
Do not add a redundant assessed counter to its DTO or schema.

Preserve legacy JSON fields, v1 fields and reasons, HTML payloads, and score values.
For an empty selection, legacy JSON and HTML still write no file; v1 still writes a fresh empty report.
The minimum failure must survive both empty-report paths, including `writeEmptyV1Report`.
Do not return only that writer's nil error and discard the gate failure.
Keep the existing empty-destination safety checks effective.

A future format can expose the complete decision, configured count bounds, and all violations as structured data.
Use the repository's explicit versioned-format seam when that is required; do not silently extend the closed v1 schema.
This issue requires diagnostics and failure, not a new machine-readable format.

## Cross-cutting boundaries

| Layer and canonical incumbent | Required treatment |
| --- | --- |
| CLI binding: `cmd/unleash.go`, `cmd/internal/flags/flags.go` | Add integer entries to `unleashLimitFlags`; reuse Cobra, pflag, defaults, binding, and aliases. No new flag framework. |
| Runtime configuration: `internal/configuration/configuration.go` | Validate effective values before module discovery, workdir creation, coverage, or mutant execution. Keep key-specific errors and existing combined validation. |
| File schema: `docs/docs/schema/configuration.json` | Add optional integer leaves under `unleash.threshold`, with matching defaults and bounds. It is an editor schema, not a runtime loader. |
| Reference parity: `cmd/schema*_test.go` | Keep bound keys, schema leaves, types, defaults, bounds, and the complete configuration example consistent. Do not add a second settings inventory. |
| Discovery and execution: engine, coverage, typeinfo, diff, targets, exclusions, directives | Preserve existing selection and eligibility rules. Limits assess selected outcomes; they neither change selection nor stop execution early. |
| Host and process: workdir, `internal/process`, both executor paths | Preserve `os.Root` source isolation, rollback, bounded execution, memory admission, timeouts, process-tree cleanup, and cancellation. Limits are counts, not resource budgets. |
| OS exposure and authentication | No new child argv, environment payload, token, credential read, authentication surface, network destination, or service. Count values are local policy scalars. Existing target-test permissions remain unchanged. |
| Aggregation and DTOs: report, `internal/report/internal/structure.go` | Reuse completed records and counters. Keep count-policy facts inside the report decision; serializers project it without reevaluation. No engine dependency from report. |
| JSON and HTML validators | Preserve explicit DTOs, `encoding/json`, v1 validation, HTML status mapping, source checks, escaping, and CSP. Do not score the viewer's lossy statuses. |
| Persistence: `checkDestinations`, `checkJSONV1Destination`, `writeReportFile` | Preserve alias, source/module collision, final-link and nonregular checks; temporary-file replacement; permissions; close and cleanup errors. No database or new artifact. |
| Errors and observability: execution, `main`, `internal/log`, `report/logger.go` | Use fixed limit names and numeric counts. Keep errors visible in silent mode and information suppressible. Status filters must not hide gate failures or change counters. No raw configuration, environment, child output, or source in new diagnostics. |
| Architecture and workflow | Reuse both architecture models, `scripts/check-design.sh`, Make checks, hooks, lint ratchet, CI platform tests, and CI mutation testing. No model expansion, baseline allowance, workflow permission, or maintainer-tooling edit. |

The implementation must update the configuration reference's complete default example, threshold reference, and `commands/index.md#exit-codes` together.
Also correct the empty-filter descriptions that currently promise no threshold check whenever no mutant matches.
Keep their percentage bypass wording precise while describing the new minimum.
Do not change `.changeling.yaml` or CI to opt this repository into new gates without a separate requirement.

## Extension seam and evidence

Keep each bound and its enablement semantics with the configuration key.
Keep status selection, comparison, and diagnostic identity together at the report decision boundary.
A further count gate should extend that small local representation without changes to engine, runner, or output writers.
Do not build a generic policy language, plugin interface, service, or public gate registry for four comparisons.

Later sample, replay, and incomplete-part workflows must respect their own assessment restrictions; these limits must not grant them permission to assess.
Future scoped thresholds and merged reports must reuse this same decision after their scope and completeness checks.
An enabled maximum of zero is an active gate for those future compatibility checks.

Required behavioral evidence includes defaults, explicit zero, equality, each side of each bound, and several simultaneous violations.
Cover the ten-killed/ninety-timeouts example without changing its 100% score formulas.
Cover empty, dry-empty, skipped/equivalent-only, uncovered-only, and each inconclusive-only result set.
Check percentage precedence, all count diagnostics, silent mode, output filters, report creation on gate failure, and write-error precedence.
Verify unchanged v1 schema validity and percentage assessment even when the process fails a count limit.

Exercise CLI, YAML, environment, and precedence, including zero overriding a nonzero file value.
Reject invalid types, fractions, nonfinite numbers, values below the sentinels, and numeric overflow through the runtime validator.
Reuse `isolateConfig`, `initIsolated`, configuration reset, logger reset, `t.Setenv`, `t.TempDir`, direct assertions, and offline schema tests.
Keep shared-state tests serial; use the existing integration build tag for tests that build Go programs.
Demonstrate the new assertions failing before implementation, then run targeted race tests.
CI owns broad tests, platform runs, and mutation evidence; do not run the full suite or mutations locally.

## Preflight evidence

`make architecture-design` passed against model SHA-256 `1f8728c06ad5cbf4f3a3363814c2e93b7e645a953d8a077bc442645005d427fb`.
The affected rules are ARCH001 ownership, ARCH002 imports, ARCH003 compatible contracts, and ARCH004 trust boundaries.
This checks declared relationships and assertions; it does not prove runtime behavior.
The architecture models and baselines require no change.

`make policy`, explicit-file pre-commit hooks, and the explicit-path documentation check passed, including secret scanning.
JSON syntax validation and `git diff --check` passed.
No runtime tests were run for this design-only change.

## Non-goals

No implementation in this preflight.
No altered mutation eligibility, status classification, score denominator, resource limit, timeout tuning, retry, or early termination.
No scoped thresholds, sampling, replay, shard merge, history store, telemetry, upload, new schema version, or new output destination.
No new validation framework, exception hierarchy, workflow logic, dependency, package, architecture rule, or baseline growth.
No commits, publication, pull request, or merge.
