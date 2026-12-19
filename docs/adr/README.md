# Architecture decision records

This directory holds the architecture decision records (ADRs) of Changeling.
This index lists the ADRs of both ADR directories and their status on 2026-12-19.
Each ADR keeps its original status line and rationale.
A current-context note in an ADR records later changes to its facts.

[ADR 0021](0021-test-effectiveness.md) records the decision for comparisons of test effectiveness.
It takes effect when #319 merges.

## docs/adr

[ADR 0020](0020-large-scale-execution.md) records how Changeling verifies the work before it assesses a mutation run.
It takes effect when #318 merges.

| ADR | Decision | Status |
| --- | --- | --- |
| [0001](0001-module-path.md) | Use the module path of the fork | Replaced by 0016. |
| [0002](0002-binary-name-and-versions.md) | Keep the binary name and use semantic versions from release-please | Accepted. The change for #64 merged. 0016 replaces the binary name and the documentation site decisions. |
| [0003](0003-upstream-changes.md) | Take upstream changes by cherry-pick | Accepted. The change for #64 merged. |
| [0004](0004-architecture-model-checks.md) | One architecture model for repository checks and design review | Accepted. The change for #76 merged. |
| [0005](0005-static-lint-parser.md) | Keep the lint declaration parser independent of application code | Accepted. The change for #77 merged. |
| [0006](0006-bounded-memory-for-mutation-runs.md) | Bound the memory of a mutation run with a cgroup-v2 runner | Accepted. The change for #127 merged. Its current-context note records the later per-mutant budget. |
| [0007](0007-dev-merge-queue.md) | Merge pull requests to dev through a merge queue | Accepted. The change for #151 merged. |
| [0008](0008-equivalent-mutant-annotations.md) | Annotate one equivalent mutant in the source | Accepted. The change for #201 merged. Amended by 0009, ignore mutant directives. |
| [0009](0009-ignore-mutant-directives.md) | Ignore mutants with a source directive | Accepted. The change for #9 merged. |
| [0009](0009-temporary-build-cache.md) | Use a temporary Go build cache for each run | Accepted. The pull request for #8 merged. |
| [0010](0010-maintainer-integrations-in-the-canonical-repository.md) | Run maintainer integrations only in the canonical repository | Accepted. The change for #231 merged. |
| [0011](0011-mutant-eligibility-type-information.md) | Create only mutants that can build | Accepted. [PR #234](https://github.com/OpenRAE/go-rae-gremlins/pull/234) delivered the change for #222. |
| [0012](0012-descartes-extreme-mutation.md) | Add the Descartes extreme mutation types | Accepted when #2 merges. |
| [0013](0013-mutant-schemata.md) | Build the test binaries once with mutant schemata | Accepted when #241 merges. |
| [0014](0014-html-report.md) | Write an HTML report with the mutation-testing-elements viewer | Accepted when #10 merges. |
| [0015](0015-versioned-json-report.md) | Offer an opt-in versioned JSON report with persistent mutant IDs | Accepted when #266 merges. |
| [0016](0016-rename-to-changeling.md) | Rename the fork to Changeling | Accepted when #313 merges. |
| [0017](0017-mutant-selection.md) | Separate mutant samples from threshold decisions | Accepted when #315 merges. |
| [0019](0019-mutation-diagnostics.md) | Identify the edit and report the evidence for each attempt | Accepted when #317 merges. |
| [0023](0023-agent-workflows.md) | Use the CLI and independent runs for agent verification | Accepted when #321 merges. |

[ADR 0022](0022-requirement-evidence.md) records how to link requirement examples to mutation reports.
It takes effect when #320 merges.

Two ADRs use the number 0009.
Identify each of them by its title and file name.
The numbers do not change, because other documents link to both files.

[ADR 0018](0018-domain-operators.md) records the decision to keep domain operators in the Go registry.
It takes effect when #316 merges.

## architecture/adrs

| ADR | Decision | Status |
| --- | --- | --- |
| [ADR-001](../../architecture/adrs/001-optional-maintainer-tooling.md) | Optional maintainer tooling | Accepted. Its current-context note records the later module path, base branch, and checks. |

ADR-001 uses a separate numbering from `docs/adr`.
It is not the same decision as ADR 0001.
