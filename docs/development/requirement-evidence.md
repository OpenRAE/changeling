# Design for requirement-driven mutation testing

[Issue #320](https://github.com/OpenRAE/changeling/issues/320) covers design and planning only.
The [user journeys](requirement-evidence-journeys.md) lead to [ADR 0022](../adr/0022-requirement-evidence.md).
The proposed `requirements` command answers one question.
Which reviewed violations of a rule did the tests detect in this run?

## Choose an edit

Keep the rule in its existing specification, issue tracker or acceptance test catalog.
Use its stable identifier and revision, such as a document section and a commit.
A team can maintain the links in Git or export the same JSON from its existing tools.
A reviewer checks that each example gives an input, the expected behavior and the violation the edit introduces.

For example, use the [parity module](../../internal/engine/testdata/parity/go.mod) at commit `7ca7b3b`.
Run the existing [discovery command](../docs/usage/commands/unleash/index.md#dry-run) from that module.

```sh
changeling unleash --include-functions '^Below$' --dry-run \
  --output-format=json-v1 --output-edit-text --output candidates.json
```

Discovery can run tests for coverage.
Protect the optional [edit text](../docs/usage/commands/unleash/index.md#output-edit-text) as source code.
Inspect the module, physical file, range, function, mutation type and replacement before copying the ID.
In [calc/calc.go](../../internal/engine/testdata/parity/calc/calc.go), the [boundary mutation](../docs/usage/mutations/conditionals_boundary.md) replaces `<` at byte offset 668 with `<=`.
The negation at that site has a different ID.

The proposed `links.json` uses an illustrative requirement from the journeys.

```json
{
  "schema_version": 1,
  "go_module": "parity",
  "requirements": [
    {
      "id": "ORDER-7",
      "revision": "3",
      "violations": [
        {
          "mutant_id": "gremlins-mutant-v1:cc4a29888e1c8022f7ef331d4527ccbad394c9b7be0f7c15cc7c1131a879ba11",
          "example": "Below(2, 2) must return false. Changing < to <= returns true."
        }
      ]
    }
  ]
}
```

Use one entry per requirement ID and one revision per entry.
An empty `violations` array means the team has no reviewed example for that rule.
An edit may violate several rules, with a separate justification for each.
Examples are private review notes. Changeling never evaluates them or retrieves a specification.

The [mutation registry](mutation-registry.md) defines available edits, including [extreme mutations](../adr/0012-descartes-extreme-mutation.md).
A link cannot add a patch or override [eligibility](../adr/0011-mutant-eligibility-type-information.md), [ignore directives](../adr/0009-ignore-mutant-directives.md) or [equivalence annotations](../adr/0008-equivalent-mutant-annotations.md).
If the registry lacks a suitable edit, leave the gap visible.

## Run and inspect

First establish that the original tests pass under the intended settings.
A supplied coverage profile alone cannot establish that baseline.
Use the normal [target filters](mutation-targets.md) and the existing [versioned report](versioned-json-report.md).
The first command exists today. The last two show the proposed console and file interfaces.

```sh
changeling unleash --include-functions '^Below$' --output-format=json-v1 --output run.json
changeling requirements --links links.json --report run.json
changeling requirements --links links.json --report run.json --output evidence.json
```

The links select observations from the report. They do not select tests or limit the work of `unleash`.
A valid report may contain many unrelated edits or no mutants.
Match the module exactly and look up each full ID once per requirement.
Never substitute another mutation by name, location or similarity.

## Interpret the evidence

Reject a dry run as evidence, even if it includes coverage.
For completed runs, preserve each original status and apply these interpretations.

| Report observation | Requirement evidence | What to check |
| --- | --- | --- |
| `KILLED` with a test invocation | Killed | The run detected the edit. Check the failure before attributing it to the example. |
| `LIVED` with a test invocation | Surviving | The run did not detect the edit. Check assertions, test scope and whether the example applies. |
| `NOT COVERED` | Uncovered | Check the coverage inputs and the path to the site. |
| `NOT VIABLE` | Invalid | The mutant failed to build. Review the edit and build environment. |
| `TIMED OUT` or `MEMORY ERROR` | Inconclusive | Check resource limits and repeat if appropriate. |
| `RUNNABLE`, `SKIPPED` or `EQUIVALENT` | No test result | Inspect selection or annotations. Preserve the distinction between these statuses. |
| `KILLED` or `LIVED` with execution method `none` | Inconclusive | No test process ran. Do not count detection or survival. |
| Linked ID absent | Missing | Check source revision, filters, directives and eligibility. Absence alone gives no cause. |
| No links for this rule | No example | Review whether any available edit represents the rule. |

A test invocation uses `go_test` or [`schemata`](../adr/0013-mutant-schemata.md).
The report records the final [test selection](../docs/usage/commands/unleash/index.md#test-selection).
It cannot establish which individual tests ran, which assertion failed or whether the failure was repeatable.
A kill is evidence of sensitivity to one change. Even a complete set of kills cannot prove compliance.

Show the requirement ID and revision, counts by outcome and each linked ID with its outcome.
Include the original status, location, mutation type, execution method and selection mode when available.
Keep the full scope and selected test names in the input report, accessible by mutant ID.
Order requirements and links by identifier in both outputs.
The separate versioned JSON file includes the module name and the SHA-256 digest of each input file.

For two links with one kill and one missing ID, show one of each.
Keep gaps visible even if every observed mutant was killed.
Never add counts across rules to compute a score. A shared mutant still counts once in the original run.
The command returns 0 for a valid analysis, including gaps, and 1 for input or output errors.
It issues no compliance verdict and leaves threshold decisions to `unleash`.

## Boundaries and failure handling

```mermaid
flowchart LR
  spec[Specification and human review] --> links[(Local links)]
  engine[Existing unleash run] --> run[(Local json-v1 report)]
  links --> cmd[requirements command]
  run --> cmd
  cmd --> report[Validate and match in internal/report]
  report --> console[Console observations]
  report --> file[(Optional evidence JSON)]
```

- `cmd/changeling.go` registers a Cobra subcommand with explicit local flags.
  Preserve root configuration and silent mode. Add no configuration keys or network clients.
- `internal/report` owns one interpretation for both outputs.
  Reuse the wire types in `internal/report/internal`, status constants in `internal/mutator` and applicable checks from `internal/report/v1.go`.
  Keep engine and schemata dependencies out of reporting.
- Reuse Go's `encoding/json` and the existing `jsonschema/v6` library for offline schema tests.
  Keep the [closed report schema](../docs/schema/report-v1.json), legacy JSON and [HTML](../adr/0014-html-report.md) unchanged.
  Document the separate link and evidence schemas with their respective commands.

Treat both inputs as untrusted local data.
Reject malformed or ambiguous JSON, duplicate keys, unsupported versions, unknown fields, incorrect types and missing or blank required values.
Reject empty requirement lists, repeated requirement IDs, duplicate links within a rule, malformed IDs and module mismatches.
Validate report structure, unique mutant IDs, counts and execution metadata before producing any observations.
A malformed report is an input error. A valid report with a missing ID is a useful result.

Read only the specified data files for analysis. Never open paths or run commands from their contents.
Escape control characters in displayed fields and omit examples, edit text, source, test output and host paths.
Treat identifiers and locations as project data when sharing artifacts.
Reuse report destination checks and atomic replacement with mode `0600` before umask.
Reject aliases of either input, symlinks, nonregular destinations and protected source or module targets.

## Reproduce a result

Retain the exact report and links together with the production and test revisions, tool versions, Go settings, run arguments and coverage inputs.
Use a fresh destination per run and check the producer's exit status.
Codes 10 and 11 indicate threshold failures. Preserve that failure separately when analyzing a fresh report.
After cancellation or execution failure, never read an old file as the latest run.

[ADR 0015](../adr/0015-versioned-json-report.md) binds IDs to the module, physical path, byte range, original bytes, mutation type and edit.
[ADR 0016](../adr/0016-rename-to-changeling.md) preserves the `gremlins-mutant-v1` prefix.
Test changes can preserve an ID. A moved site can lose it.
Surrounding code can change behavior without changing the ID.
Review the links after changes to production code or the rule.

The report cannot authenticate its origin or identify a checkout.
The caller must verify the saved artifacts against the intended run.
Input digests identify the analyzed bytes and provide no assurance of origin.
Comparing observations needs comparable settings and reviewed links.
The design needs no history service, sampling, automatic test attribution or replay engine.

[Sampling](https://github.com/OpenRAE/changeling/issues/315) could leave a linked ID missing.
[Additional mutations](https://github.com/OpenRAE/changeling/issues/316) would still need explicit review.
[Diagnostics](https://github.com/OpenRAE/changeling/issues/317) could help investigate why a test failed.
[Run completion](https://github.com/OpenRAE/changeling/issues/318) and [revision comparisons](https://github.com/OpenRAE/changeling/issues/319) address separate questions.
These proposals are independent of this command.

## Delivery and validation

1. Deliver the link format, validation, matching and console command together.
   Compare two copies of the parity fixture with the same production code.
   Remove only the equality assertion in one copy. Check for `LIVED` there and `KILLED` with the original test.
   Check the other edit at the same site stays separate. Exercise each outcome, mixed results, shared links and rejected inputs with fixtures.
2. Use the same observations for the optional JSON output and a CI example.
   Check the schema, ordering, input digests, privacy, destination protection and agreement with console results.
   Exercise threshold failure and stale artifact handling in the example.

Each delivery issue owns its detailed design, CLI help, tests and user documentation.
There is no new GUI or deployment component.

## Architecture review

The [design input](../../.architecture/designs/320.json) projects compatible CLI, report and exit code changes.
At `7ca7b3b6fd57586745d242379d4a3df726450ffa`, `make architecture-design` passed ARCH001, ARCH002, ARCH003 and ARCH004.
The model SHA-256 was `1f8728c06ad5cbf4f3a3363814c2e93b7e645a953d8a077bc442645005d427fb`.
The projection changes no package boundary, policy, trust destination or structural model.
Repeat the [architecture checks](architecture.md) with the concrete changes in each delivery issue.
