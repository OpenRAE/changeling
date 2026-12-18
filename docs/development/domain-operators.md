# Domain faults and Go mutation operators

This design for [issue #316](https://github.com/OpenRAE/changeling/issues/316) follows the [user journeys](domain-operator-journeys.md) and [ADR 0018](../adr/0018-domain-operators.md).
It describes proposed behavior against `dev` at `7ca7b3b6fd57586745d242379d4a3df726450ffa`.
The [mutation reference](../docs/usage/mutations/index.md) describes the existing operators.

## Start with an observable failure

Consider a handler that returns the same rejection response before and after a faulty write.
An assertion on the response misses the write.
The test needs a ledger that records calls and an assertion that the ledger stayed unchanged.
The operator only needs to remove the early return.

| Journey and issue | One change | Evidence that the test detects it |
| --- | --- | --- |
| Refund refusal [#299](https://github.com/OpenRAE/changeling/issues/299) | Remove the return in `if !allowed { return denied }`. Keep the condition and later statements. | The fake ledger records a write after refusal. |
| Partial read [#293](https://github.com/OpenRAE/changeling/issues/293) | In `if err != nil { return n, err }`, replace the returned `err` with `nil`. | A check on `n` still passes. The assertion on the error fails. |
| Cancellation [#297](https://github.com/OpenRAE/changeling/issues/297) | In `store.Read(ctx, key)`, replace only `ctx` with `context.Background()`. | A fake adapter sees a live context when the caller supplied a cancelled one. |
| Cleanup [#298](https://github.com/OpenRAE/changeling/issues/298) | Omit one `defer handle.Close()` or `defer mu.Unlock()`. | A close counter stays zero, or a nonblocking lock probe fails after the call returns. |

These cases cover authorization, business rules, error propagation, concurrent work and resource ownership.
They avoid timing assumptions and use only local test doubles or an uncontended lock.
An omitted deferred call can have any purpose.
The tool cannot certify that it releases a resource.
A kill shows a test failure. Review the failing assertion to identify its cause.

## Which sites qualify

Each operator needs both a supported syntax shape and positive evidence from the type checker.
A name such as `err`, `Close` or `context` alone proves nothing.
Start with forms that have a direct local check.

- **Guard return.** Use a simple `if` without an `else` and with a sole return in its body.
  Require a following statement in the same block.
  Allow a bare return or simple values whose removal preserves other effects and valid bindings.
  Exclude calls, receives, expressions that can panic and edits that make a declaration unused.
- **Error result.** Require the same variable in the non-nil check and the returned error slot.
  Check the binding of `nil` and its assignability to that slot.
  Exclude shadowed variables, computed results in that slot and implicit returns.
  Keep the other results and their evaluation order.
- **Context argument.** Require a direct context parameter at a resolved argument position for `context.Context`.
  Resolve the standard package and its usable local import name at the call site.
  Exclude shadowed imports, computed arguments, calls that already pass a background context and ambiguous signatures.
  Keep the receiver and other arguments intact.
  Reject any replacement that would leave an unused local variable.
- **Deferred call.** Start with a resolved zero-argument method on a simple variable with a direct receiver.
  Exclude computed receivers, implicit pointer dereferences and edits that leave unused names or imports.
  Do not remove an acquisition or another statement.

These restrictions keep the edit small.
The type checker cannot prove business relevance, test determinism or equivalence.
For example, the guard and error operators could both apply to the same return.
One removes the statement and permits later work.
The other preserves control flow and changes one result.
Give the edits distinct types and ranges.

## How the components cooperate

```mermaid
flowchart LR
  config[CLI and configuration] -->|enabled types and scope| discovery[Engine discovery]
  module[(Local Go module)] -->|packages| facts[Type information]
  module -->|source| discovery
  facts -->|facts by file and offset| discovery
  discovery -->|original site| spec[Built-in spec]
  spec -->|canonical edit| identity[Persistent ID and range]
  spec -->|reversible edit| worker[Worker copy and Go tests]
  identity --> report[Completed results]
  worker -->|actual method and outcome| report
  report --> output[Console and local reports]
```

### Public selection and discovery

Keep one description per type in `internal/mutator` for its public name, category, default, report key and explanation.
Keep the eligibility and edit rules in the [engine registry](mutation-registry.md).
The registry checks one spec per type and preserves registration order for each token.
Metadata order must preserve existing flags and discovery order independently.

Each operator adds one type, disabled by default, through the existing `unleash` flag, configuration and environment bindings.
Keep [Descartes](../adr/0012-descartes-extreme-mutation.md) limited to its extreme types.
Use existing [target filters](mutation-targets.md) for the application package and function.
Enabling a type does not disable other types.
There is no new command or domain profile.

Reuse `internal/typeinfo.Load` after coverage with the run's build tags and cache.
Collect only the necessary facts from `go/packages` and `go/types`.
Key them by physical module-relative file and byte offset.
The discovery parser has a separate syntax tree, so node addresses cannot join the two passes.
Keep type objects and package graphs out of worker and report data.

A failed package load stops the run.
For incomplete package types, keep the diagnostic and omit new sites that lack evidence.
Existing operand checks retain their behavior.
An unsupported site contributes no mutant or status.
An explicit equivalence directive that no longer binds still fails validation.

Extend `inspectTokens` and `NodeToken` for the relevant statement or argument locations.
Share eligibility with [equivalence binding](../adr/0008-equivalent-mutant-annotations.md), even for disabled types.
Honor [ignore directives](../adr/0009-ignore-mutant-directives.md) before creation.

Use the original statement or identifier range for the diff and the physical start for directives.
Use the execution point of the edited statement for coverage and test selection.
For a guard, coverage of the condition alone does not establish that the return ran.
Preserve existing skip, equivalence and coverage precedence.

### Identity before execution

Today `spec.edit` returns a `schemata.Edit`.
Both `computeMutantIdentity` and `mutant.candidate` depend on it.
Returning no edit for an eligible mutant would break [identity](versioned-json-report.md), including in a dry run.

Keep the canonical edit in the engine and make conversion to a schemata candidate optional.
The four cases need one additional operation.
Replace one original range with text that the spec determines.
An empty replacement removes the statement.
The spec supplies this description from the same decision as its reversible syntax edit.
It accepts no replacement text from the caller.

Capture the physical range, original digest and edit meaning before workers touch the shared tree.
Preserve every existing identity vector and the [ID prefix](../adr/0016-rename-to-changeling.md).

For these edits, decline placement in `mutant.candidate` and use the existing ordinary executor.
A mixed run can still place supported edits in the schema build.
A missing canonical edit remains an error.
Neither the report nor `internal/schemata` needs a second registry.

### Isolation and classification

Keep `mutant.Apply` under the file lock.
Restore the shared syntax tree before releasing the lock, including on print or write failure.
Confine file writes to the worker copy with `os.Root`.
After the bounded test process ends, restore the original worker bytes.
Discard the copy on apply or restoration failure and return the error.

Tests still execute with the operator's permissions.
A changed guard or cleanup can affect an external system if the target tests contact it.
A worker copy isolates file edits only.
Use isolated fixtures without live accounts, external storage or shared locks.

| Observation | Evidence |
| --- | --- |
| Dry run or no execution | Keep the discovery status and report execution method `none`. Coverage can still run tests. |
| Ordinary fallback | Report `go_test`. Successful tests give `LIVED`. A classified test failure gives `KILLED`. |
| Build failure | Use `NOT VIABLE` for recognized build failures. Check eligibility if this repeats. |
| Timeout or memory limit | Keep `TIMED OUT` and `MEMORY ERROR` separate from kills. |
| Cancellation, unexpected signal, process or restoration error | Fail the run. Do not publish a successful assessment. |

## What consumers can rely on

Pass immutable data through `report.Completed`.
Keep the existing console, legacy statistics, [HTML](../adr/0014-html-report.md) and [versioned JSON](../adr/0015-versioned-json-report.md) paths.
Keep physical ordering, status totals, score denominators and threshold exits unchanged.
An empty result cannot establish that the project tests detect the fault.

The [version 1 schema](../docs/schema/report-v1.json) enumerates mutation types and edit kinds.
Extend those lists and the corresponding validation together for opt-in edits.
Preserve the fields, existing values and output for old selections.
Readers that validate against an older schema must update before enabling new operators.
Keep replacement text behind `--output-edit-text` and protect HTML as source.
Do not add raw type data, diagnostic output or project rules to reports.

## Why stop here?

The existing boundary operator can already change a comparison at a refund limit.
A project supplies amounts, rounding rules, roles and expected ledger entries.
A name pattern cannot infer those rules.
A project language or plugin would add validation and execution paths without helping these four cases.

Changing lock order or removing arbitrary channel operations could turn scheduling differences into misleading failures.
Start with deterministic cancellation and release observations.
Loss of error wrapping, Boolean constants, slice bounds and map presence have separate examples in issues #292 and #294 through #296.
They need no change for these journeys.

## Delivery and validation

[Issue #291](https://github.com/OpenRAE/changeling/issues/291) covers public metadata.
The canonical edit and schemata conversion can change independently of metadata.
Each operator in the first table needs both results and can then ship separately.
Each delivery issue owns its detailed design and documentation.

- Compare existing names, defaults, counts, order and ID vectors before and after the shared changes.
- For each operator, check one supported and one misleading site, including missing facts.
  Check the exact edit, range, directive binding and byte restoration.
- In CI, compare a weak test with a stronger assertion on the same ID.
  Repeat with schemata requested and check the actual method and outcome.
  Use a bounded fixture for cleanup failures.
- Check offline schema validation, default source omission and mixed old and new results.
  Use targeted race tests locally and the existing full and mutation checks in CI.

The [design input](../../.architecture/designs/316.json) checks projected relationships and compatible contracts.
The proposal changes no runtime code, model structure or trust boundary.
`make architecture-design` passed rules `ARCH001` through `ARCH004` against model SHA-256 `1f8728c06ad5cbf4f3a3363814c2e93b7e645a953d8a077bc442645005d427fb`.
