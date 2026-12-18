# Versioned JSON report (#266)

This note describes the design of the versioned JSON report for [issue #266](https://github.com/OpenRAE/changeling/issues/266).
The [preflight note](versioned-json-preflight.md) records the repository assessment and guardrails.
[ADR 0015](../adr/0015-versioned-json-report.md) records the contract decision.

## Architecture

Two optional settings extend the `unleash` output contract:

| Flag | Configuration key | Environment variable | Default |
| --- | --- | --- | --- |
| `--output-format` | `unleash.output-format` | `CHANGELING_UNLEASH_OUTPUT_FORMAT` | `json` |
| `--output-edit-text` | `unleash.output-edit-text` | `CHANGELING_UNLEASH_OUTPUT_EDIT_TEXT` | `false` |

`cmd/unleash.go` binds both flags through `flags.Set`.
`internal/configuration` validates both keys in `Validate` before coverage starts:

- `unleash.output-format` accepts only `json` and `json-v1`.
- `unleash.output-format=json-v1` requires a non-empty `unleash.output` path.
- `unleash.output-edit-text=true` requires a non-empty `unleash.output` path and `unleash.output-format=json-v1`.

The default `json` format keeps its wire structures, file permissions, and empty-run behavior unchanged.

### Identity and discovery metadata

`internal/engine` computes mutant identity and physical metadata during file discovery, before any mutant reaches a worker.
`internal/report` does not import `internal/engine` or `internal/schemata`, and it never reopens source files.

Each selected mutant gets a domain-separated SHA-256 identifier with the form `gremlins-mutant-v1:<hex>`.
The engine hashes a compact JSON array encoded with `encoding/json` (`SetEscapeHTML(false)`), with no indentation or trailing newline:

`["gremlins-mutant-v1", module, file, start, end, type, original_digest, [edit_kind, to, values]]`

| Input | Source |
| --- | --- |
| `module` | The validated module path from `gomodule.GoModule.Name`. |
| `file` | The slash-separated physical path relative to `GoModule.Root`. |
| `start`, `end` | Zero-based byte offsets in the original file (`[start, end)`). |
| `type` | The public `mutator.Type.String()` name. |
| `original_digest` | Lowercase SHA-256 hex of `src[start:end]`. |
| `edit_kind`, `to`, `values` | Symbolic edit from `spec.edit`: `replace_token`, `double_negation`, or `add_return`. |

An eligible mutant without a valid `spec.edit` or local module path fails discovery with an error.
The identifier stays constant across worker order, scan roots, and test-only edits.
Different mutations at one site produce different identifiers.

Discovery also captures the physical `Range` (`PositionFor(..., false)`), the nullable `Function` (`Name` or `Type.Method` from `NodeToken.owner`), and optional `EditText`.
When `unleash.output-edit-text` is false, `Completed` retains no edit text or file source for JSON output.
When `unleash.output-edit-text` is true, discovery records `kind`, `original` (`src[start:end]`), and `replacement` (`to`, `!!`, or `return ...`).

### Execution facts and report wire contract

`ExecutorResult` carries actual `report.Execution` facts from `mutantExecutor` and `schemaExecutor` to `Engine.execute`:

- `Method`: `go_test` for `go test` runs (including schemata fallbacks), `schemata` for prebuilt binary runs, or `none` when no test process ran.
- `Elapsed`: the measured duration of `process.RunBounded` for the mutant invocation, or `nil` when `Method` is `none`.
- `TestSelection`: `Mode` (`selected`, `whole_suites`, `not_run`, or `unknown`), final `Packages` scope, and selected `Tests` names.

`Results` carries a `Scope` snapshot taken from `GoModule`, `Targets`, and `configuration` before execution starts.
`internal/report/internal/structure.go` defines explicit `json-v1` wire structures beside the unchanged legacy types.
`docs/docs/schema/report-v1.json` defines the JSON Schema (Draft-07) for `schema_version: 1`.

One report-owned assessment function computes both the wire `assessment` object and the threshold `execution.ExitError` (codes 10 and 11).
`assessment.state` is `passed`, `failed`, or `not_assessed`.
`assessment.reason` uses fixed codes: `thresholds_met`, `no_thresholds_configured`, `efficacy_below_threshold`, `mutations_coverage_below_threshold`, `dry_run`, `empty_selection`, or `only_skipped_or_equivalent`.
`counts` gives an explicit integer count for every `mutator.Status` and `total`, whose value equals `len(mutants)`.

When `unleash.output-format` is `json-v1` and no mutant matches, `report.Do` validates destinations and writes a fresh empty `json-v1` file.
Cancelled, failed, or signaled runs still return an error before `report.Do` and write no report.

## Component flow

```mermaid
flowchart TD
  cfg[configuration.Validate and Targets] --> snap[Engine.Run snapshots Scope]
  snap --> parse[Discovery parses source and spec.edit]
  parse --> id[Compute gremlins-mutant-v1 ID, physical Range, Function, opt-in EditText]
  id --> exec[mutantExecutor or schemaExecutor runs process.RunBounded]
  exec --> collect[Engine.execute builds immutable report.Completed]
  collect --> check[report.Do checks destinations, invariants, and unique IDs]
  check --> assess[Single assessment decision computes wire state and threshold error]
  assess --> write[writeReportFile replaces destination with mode 0600]
```

No deployment diagram or mutant-state diagram changes.
Changeling still runs as one local CLI process that invokes `git` and `go` child processes.
Mutant statuses and lifecycle transitions do not change.

## Systems security engineering

| Item | Design |
| --- | --- |
| Protected assets | Source confidentiality, source tree integrity, report integrity, and diagnostic log safety. |
| Trust boundary | The operator supplies flags, `.changeling.yaml`, and `CHANGELING_*` variables; Changeling and target tests run with operator permissions. |
| Threat: source or reason leakage | Default reports leak proprietary code, diffs, test output, or annotation prose. Control: default `json-v1` omits source, snippets, diffs, test output, raw configuration, host paths, and `equivalent_reason`; `--output-edit-text` is opt-in and writes mode `0600` files before umask. Verification: schema and payload tests for default omission and Unix mode `0600`. |
| Threat: input-file overwrite | `--output` points at a source file, `go.mod`, `go.sum`, HTML destination, or symbolic link, including on an empty run. Control: `checkDestinations` and `writeReportFile` reject non-regular files, links, HTML collisions, reported source aliases, `go.mod`/`go.sum` aliases, and existing `.go`/`go.mod`/`go.sum` targets before writing, then replace via an exclusive temporary file. Verification: destination collision, link, and empty-run tests. |
| Threat: path escape in metadata | `CallingDir` or `//line` directives inject `..` or absolute paths into `file` or `scan_dir`. Control: discovery derives paths from `GoModule.Root` and physical `parsedFile.name`, ignores `//line`, and checks `filepath.IsLocal` and `fs.ValidPath`. Verification: `//line` and scan-root unit tests. |
| Threat: silent option or invariant bypass | Invalid format combinations or duplicate/corrupt mutant metadata produce misleading reports. Control: `configuration.Validate` rejects invalid format combinations before coverage, and `report` rejects invalid ranges, missing module names, or duplicate IDs before writing. Verification: validation and invariant rejection tests. |
| Threat: stale report on failed run | A consumer reads a previous artifact after a cancelled or failed run. Residual risk: failed runs write no success report; callers must check the non-zero exit code, as documented in the command reference. Verification: CLI failure and exit-code tests plus reference documentation. |

## Data flow diagram

```mermaid
flowchart LR
  op[Operator] -->|CLI flags and CHANGELING_ variables| cfg[configuration.Validate]
  cfgfile[(.changeling.yaml)] -->|YAML settings| cfg
  cfg -->|validated format, edit-text, filters| cmd[cmd/unleash.go]
  src[(Module Go files and go.mod)] -->|source bytes and module path| eng[Engine discovery]
  cmd -->|module, CodeData, Targets| eng
  eng -->|candidates and edits| run[Executors and process.RunBounded]
  run <-->|test commands and binaries| gocmd[go test and schema binaries]
  workdir[(Temporary workdir and build cache)] <-->|isolated files and packages| gocmd
  run -->|Completed metadata and Execution facts| rep[report.Do]
  rep -->|validated json-v1 or legacy JSON| out[(Output JSON file)]
  rep -->|console summary and exit status| op
  subgraph boundary [Operator permissions]
    cfgfile
    cfg
    cmd
    src
    eng
    run
    gocmd
    workdir
    rep
    out
  end
```

All stores stay on the local filesystem.
The operator is the only external entity, and Changeling performs no network request or remote schema lookup.

## Policy, architecture models, and ADRs

- `.architecture/designs/266.json` covers `cmd`, `cmd/changeling`, `internal/configuration`, `internal/engine`, `internal/report`, and `internal/report/internal` with compatible contract changes.
- `make architecture-design` passed against model SHA-256 `1a9183e8776d9ddcdf78c496041d116108d25bcbe256b90f73883f4a8c254eaf` for rules `ARCH001`, `ARCH002`, `ARCH003`, and `ARCH004`.
- `.architecture/model.json` and `architecture/model.yaml` need no change because package ownership and allowed import directions stay unchanged.
- `docs/docs/schema/configuration.json` adds `unleash.output-format` and `unleash.output-edit-text`.
- `docs/docs/schema/report-v1.json` defines the versioned `json-v1` report contract.
- [ADR 0015](../adr/0015-versioned-json-report.md) records the versioned JSON report and mutant identity contract.

## References

- [Go `crypto/sha256`](https://pkg.go.dev/crypto/sha256), Go 1.26.12 standard library: `Sum256` SHA-256 digest calculation (FIPS 180-4).
- [Go `encoding/json`](https://pkg.go.dev/encoding/json), Go 1.26.12 standard library: `Marshal` and `Encoder.SetEscapeHTML`.
- [Go `go/token`](https://pkg.go.dev/go/token#FileSet.PositionFor), Go 1.26.12 standard library: physical byte offsets and unadjusted positions.
- [Go `path/filepath`](https://pkg.go.dev/path/filepath#IsLocal) and [`io/fs`](https://pkg.go.dev/io/fs#ValidPath), Go 1.26.12 standard library: lexical path confinement.
- [`github.com/santhosh-tekuri/jsonschema/v6`](https://pkg.go.dev/github.com/santhosh-tekuri/jsonschema/v6), v6.0.3: offline Draft-07 schema compilation and validation in tests.
- [JSON Schema Draft-07 Validation](https://datatracker.ietf.org/doc/html/draft-handrews-json-schema-validation-01), IETF Internet-Draft: structural validation keywords.
- [CWE-59](https://cwe.mitre.org/data/definitions/59.html) and [CWE-200](https://cwe.mitre.org/data/definitions/200.html), version 4.18: link resolution before file access and unintended information exposure.
