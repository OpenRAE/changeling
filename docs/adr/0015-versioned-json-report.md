# ADR 0015: Offer an opt-in versioned JSON report with persistent mutant IDs

Status: Accepted when #266 merges.

User guide: [unleash `--output-format`](../docs/usage/commands/unleash/index.md#output-format).
Schema: [`report-v1.json`](../docs/schema/report-v1.json).
Design: [Versioned JSON report](../development/versioned-json-report.md).

## Context

Downstream tools need to match mutants across runs and detect when a run selected zero mutants.
The legacy `--output` JSON format has no schema version and no persistent mutant identifier.
When a run selects zero mutants, Gremlins writes no legacy report, so a stale file from an earlier run can remain at `--output`.
Existing consumers depend on the legacy JSON shape and default behavior.

## Decision

- Keep `--output` as the JSON output destination and keep the legacy format (`--output-format=json`) as the default.
- Add `--output-format=json-v1` (`unleash.output-format`) to select version 1 of the structured JSON report, defined by `docs/docs/schema/report-v1.json` (`schema_version: 1`).
- Add `--output-edit-text` (`unleash.output-edit-text`, default `false`) to include original and replacement text in `json-v1` records.
  Reject `json-v1` without `--output`, and reject `--output-edit-text` without `--output` and `json-v1`, before coverage starts.
- Give each `json-v1` mutant a SHA-256 identifier (`gremlins-mutant-v1:<hex>`).
  Hash the declared module, module-relative physical file, original byte range, range digest, mutation type, and registry edit semantics.
- Include the run scope, threshold assessment state with a fixed reason code, and counts for every `mutator.Status`.
  Include physical coordinates, nullable function, actual execution method, invocation elapsed time, and known test selection.
- Exclude full source text, unified diffs, child test output, host paths, and free-text annotation reasons from default `json-v1` records.
- Write `json-v1` files with mode `0600` before umask via the atomic temporary-file writer.
  Reject collisions with source and module files, and write a fresh empty `json-v1` file when zero mutants match.

## Consequences

- Existing callers that omit `--output-format` or pass `--output-format=json` see no change in report fields, permissions, exit codes, or empty-run behavior.
- Mutant IDs stay stable across worker scheduling, scan subdirectories, and test-only edits.
  Edits that move production byte offsets or change mutated bytes change the ID.
- Because `--output-edit-text` writes source ranges into the report, operators must protect edit-text reports as source code.
