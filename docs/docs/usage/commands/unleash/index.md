# Unleash

The `unleash` command runs a mutation test of a Go module. The aliases are `run` and `r`.

```shell
changeling unleash [path] [flags]
```

`path` is a directory in a Go module. The default is the current directory.
Changeling finds the module root from `path` and tests the mutants in `path` and its subdirectories.
`path` can also be the package pattern `<dir>/...`, which tests the same mutants as `<dir>`.
Changeling stops with an error before the coverage run when `path` is not an existing directory or a `<dir>/...` pattern of one.

```shell
changeling unleash
changeling unleash ./internal/engine
changeling unleash ./...
```

If the module build needs tags, use [`--tags`](#tags):

```shell
changeling unleash --tags "tag1,tag2"
```

## Run steps

1. Changeling runs the tests of the scanned directory once with a coverage profile. The tests must pass.
   With [`--cross-package`](#cross-package-testing), it runs the tests of all the packages of the module.
   With [`--coverage-profile`](#coverage-profile), it reads your profile and does not run the tests.
2. It loads the types of the packages, to select only the mutants that can build.
3. It finds the mutants and gives each one a [status](#mutant-statuses). See [Coverage](../../coverage.md).
   With [`--test-selection`](#test-selection), it first maps each test to the code that it executes.
4. It applies each runnable mutant to a copy of the module and runs `go test`. Mutants run in parallel. See [Workers](workers.md).
   With [`--schemata`](#schemata), it builds the test binaries once and runs each placed mutant with them.
5. It writes the report to the console and, if set, to the [output file](#output) and the [HTML report](#html-report).

Changeling does not look for mutants in test files, `testdata` and `vendor` directories, nested modules, and files or directories whose names start with `.` or `_`.

## Mutant statuses

| Status | Filter letter | Meaning |
| --- | --- | --- |
| `RUNNABLE` | `r` | In [dry-run mode](#dry-run), the tests cover the mutant. Changeling did not test it. |
| `NOT COVERED` | `c` | The tests do not run the code of the mutant. Changeling does not test it. |
| `SKIPPED` | `s` | The mutant is outside the [`--diff`](#diff) changes, or [coverage cannot show](../../coverage.md#code-that-coverage-cannot-show) its code. Changeling does not test it. |
| `KILLED` | `k` | A test failed with the mutant. |
| `LIVED` | `l` | All the tests passed with the mutant. |
| `TIMED OUT` | `t` | The test run took longer than its [timeout](#timeout-coefficient), so Changeling stopped it. |
| `NOT VIABLE` | `v` | The module does not build with the mutant. |
| `MEMORY ERROR` | `m` | The test run used more memory than its [limit](#memory-budget), so Changeling stopped it. |
| `EQUIVALENT` | `e` | An [annotation](../../equivalent-mutants.md) marks the mutant as equivalent. Changeling does not test it. |

A `TIMED OUT` mutant often stops a test, but the status does not show that a test detected it.

A signal from outside Changeling can terminate a test run, for example a kernel OOM kill under a cgroup memory limit.
Then the tests give no result, and the mutant gets no status.
Changeling stops the run and reports the error with the signal, for example `signal: killed`.
It does not write a report, and it exits with code 1.

## Go command settings

Changeling runs `go test` for the coverage step and for each mutant.
The `go test` command of a mutant uses `-vet=off`. `go test` reports a `go vet` finding as a build failure.
A mutant that a vet check finds is valid Go, so the tests give its status and not vet.

Each `go` command gets the environment of Changeling, so it uses the `GOFLAGS` environment variable.
Use `GOFLAGS` to give the same build flags to all test runs.
For example, monkey-patching libraries need tests that the compiler builds without inlining:

```shell
GOFLAGS='-gcflags=all=-l' changeling unleash
```

This example uses POSIX shell syntax.
For the `GOFLAGS` format, see the [Go command documentation](https://pkg.go.dev/cmd/go#hdr-Environment_variables).
Use the [`--tags`](#tags) flag for build tags. Changeling does not read build tags from `GOFLAGS` when it finds mutants.

With [`--schemata`](#schemata), a placed mutant runs its test binary without `go test`.
The binary gets the same environment, and its `GOFLAGS` also hold the `-overlay` flag of the schema build.

When the `GOCACHE` environment variable is not set, each run uses a new Go build cache in its temporary directory.
Thus the run does not add to your default build cache.
Changeling removes the cache at the end of the run, also after an error or a cancellation.
Each run compiles the standard library and the dependencies again.
To use a full cache and get faster runs, set `GOCACHE`. That cache then grows as before.

The cache can use much disk space during the run.
Set the temporary directory (`TMPDIR` on Linux and macOS) to a location with space.
The temporary directory must be outside the module.

## Cancellation

An interrupt (`SIGINT`) or a termination signal (`SIGTERM`) stops the run.
Changeling stops the coverage step and the running tests, and removes its temporary files.
It does not write a report. It reports the cancellation as an error and exits with code 1.
More signals during the shutdown do not stop it abruptly.

## Flags

Each flag has a [configuration key](../../configuration.md#reference).
A flag name also accepts `_` or `.` in place of `-`. For example, `--dry_run` is `--dry-run`.

### Arithmetic base

:material-flag: `--arithmetic-base` · :material-sign-direction: Default: `true`

Enables or disables the [ARITHMETIC_BASE](../../mutations/arithmetic_base.md) mutation type.

```shell
changeling unleash --arithmetic-base=false
```

### Conditionals-boundary

:material-flag: `--conditionals-boundary` · :material-sign-direction: Default: `true`

Enables or disables the [CONDITIONALS_BOUNDARY](../../mutations/conditionals_boundary.md) mutation type.

```shell
changeling unleash --conditionals-boundary=false
```

### Conditionals negation

:material-flag: `--conditionals-negation` · :material-sign-direction: Default: `true`

Enables or disables the [CONDITIONALS_NEGATION](../../mutations/conditionals_negation.md) mutation type.

```shell
changeling unleash --conditionals-negation=false
```

### Cover packages

:material-flag: `--coverpkg` · :material-sign-direction: Default: empty

A comma-separated list of package patterns. Each test run records the coverage of the packages that match.
Changeling gives the value to the `-coverpkg` flag of the coverage run.
When it is empty, each test records the coverage of its own package only.

```shell
changeling unleash --coverpkg "./internal/...,./pkg/..."
```

### Coverage profile

:material-flag: `--coverage-profile` · :material-sign-direction: Default: empty

A Go coverage profile that a test run outside Changeling wrote.
Changeling reads this profile and does not do its coverage run.
Use it when a CI job already runs the tests with a coverage profile.
On a large test suite, this can save much time.

The flag needs [`--coverage-elapsed`](#coverage-elapsed).
A relative path starts at the current directory, not at the module.

```shell
go test -count=1 -coverprofile=coverage.out ./...
changeling unleash --coverage-profile=coverage.out --coverage-elapsed=2m30s
```

Changeling still downloads the modules and builds the packages before the mutants run.
It stops with an error when the file does not exist, or when it is not a Go coverage profile.
The error does not show the contents of the file.

The profile must come from a test run that passed, on the same source.
These settings of the test run must agree with the settings of Changeling:

| Changeling setting | Test run of the profile |
| --- | --- |
| The `path` argument | Runs the tests of the packages in `path`. In [integration mode](#integration-mode), runs the tests of all the packages of the module. |
| [`--cross-package`](#cross-package-testing) | Outside integration mode: runs the tests of all the packages of the module. Without `--coverpkg`, uses `-coverpkg` with the packages in `path`. |
| [`--integration`](#integration-mode) | Runs the tests of all the packages of the module. |
| [`--coverpkg`](#cover-packages) | Uses the same `-coverpkg` value. |
| [`--tags`](#tags) | Uses the same `-tags` value. |

[//]: # (@formatter:off)
!!! warning
    Changeling cannot find a profile that does not agree with the source or with these settings.
    Such a profile gives incorrect mutant coverage. For example, code that the tests run can show `NOT COVERED`,
    and code that changed can show the coverage of other code.

[//]: # (@formatter:on)

With [`--test-selection`](#test-selection), Changeling still runs each test alone to make the test map.
Integration mode ignores `--test-selection`, so then Changeling makes no test map.
The profile does not show which test ran a block, so it cannot replace the test map.

### Coverage elapsed

:material-flag: `--coverage-elapsed` · :material-sign-direction: Default: empty

The time of the test run that wrote the [coverage profile](#coverage-profile).
Write it as a positive Go duration with a unit, for example `90s` or `2m30s`.
Changeling stops with an error when the value is empty with a profile, is not a duration, or is not more than zero.
It also stops with an error when you set this flag without `--coverage-profile`.

Changeling uses this time in place of the time of its coverage run.
Thus it sets the [fallback timeout](#timeout-coefficient) of each test run.
Before Changeling measures its own coverage run, it builds the packages and their dependencies into the build cache.
Thus its time includes almost no build time.
A time that includes the build time of your test run gives longer timeouts.
A time that is shorter than the real time can give `TIMED OUT` mutants that the tests detect.

```shell
changeling unleash --coverage-profile=coverage.out --coverage-elapsed=90s
```

### Coverage peak memory

:material-flag: `--coverage-peak-memory` · :material-sign-direction: Default: empty (unknown)

The peak memory of the largest process of the test run that wrote the [coverage profile](#coverage-profile).
Write it as a positive byte count with an optional binary unit: `K`, `M`, `G`, or `T`.
Changeling stops with an error when you set this flag without `--coverage-profile`.

Changeling uses this value in place of the peak memory of its coverage run.
Thus it sets the memory limit of each mutant test run. See [Memory budget](#memory-budget).
When the value is empty, Changeling does not know the peak memory.
Then each test run gets the full budget, so only one mutant test runs at a time.
A value that is smaller than the real peak can give `MEMORY ERROR` mutants.

On Linux, GNU `time -v` shows the peak memory of the largest process as "Maximum resident set size", in kilobytes.

```shell
changeling unleash --coverage-profile=coverage.out --coverage-elapsed=90s --coverage-peak-memory=300M
```

### Cross-package testing

:material-flag: `--cross-package` · :material-sign-direction: Default: `false`

Runs the tests of the packages that depend on the package of the mutant, in addition to the tests of its package.
A dependent package imports the package of the mutant, directly or through other packages, in its code or in its tests.
Without this flag, a mutant that only the tests of another package detect is `LIVED` or `NOT COVERED`.

```shell
changeling unleash --cross-package
```

With this flag:

- The coverage run runs the tests of all the packages of the module, with coverage of the scanned packages.
  A [`--coverpkg`](#cover-packages) value replaces the scanned packages.
- Changeling runs `go list` once to find the dependent packages in the whole module, also outside `path`.
- The `go test` command of a mutant tests its package and the dependent packages, one package at a time.

Each mutant builds and tests more packages, so the run is slower and can use more memory.
The mutants run with `go test`, and not with [`--schemata`](#schemata).
[Integration mode](#integration-mode) ignores this flag, because each mutant runs the tests of the whole module.

### Exclude files

:material-flag: `--exclude-files`/`-E` · :material-sign-direction: Default: empty

A Go regular expression. Changeling does not find mutants in a file whose path matches it.
The path is relative to the scanned directory and uses `/`.
Excluded files have no mutants, so the thresholds do not count them.
Changeling always excludes test files.
To exclude one mutant and not a file, see [equivalent mutants](../../equivalent-mutants.md) and [ignore mutants](../../ignore-mutants.md).

```shell
changeling unleash --exclude-files "_(gen|wrap)\.go$"
```

Use the flag more than once to give more expressions. Changeling excludes a file that matches one of them.

```shell
changeling unleash -E "_(gen|wrap)\.go$" -E "^(generate|wrap)/" -E "internal/super_old/"
```

An expression that does not compile stops the run with an error.

### Descartes

:material-flag: `--descartes` · :material-sign-direction: Default: `false`

Runs only the Descartes extreme mutation types:
[EXTREME_VOID](../../mutations/extreme_void.md), [EXTREME_ZERO](../../mutations/extreme_zero.md),
and [EXTREME_CONSTANT](../../mutations/extreme_constant.md).
The other mutation types do not run. The mutation type flags and keys do not apply.

```shell
changeling unleash --descartes
```

### Diff

:material-flag: `--diff`/`-D` · :material-sign-direction: Default: empty

A Git branch or commit. Changeling tests only the mutants in the code that changed since the merge base of this reference and the current commit.
The changes include the changes that are not committed.
Other covered mutants get the `SKIPPED` status.
When it is empty, Changeling tests all the covered mutants.

Changeling reads only the changes in the directory that it scans.
The module can be in a subdirectory of the Git repository.
A change outside the scanned directory selects no mutant.

#### Branch merge base

```shell
changeling unleash --diff "origin/main"
```

#### Commit

```shell
changeling unleash --diff "b62af323"
```

#### PR

```shell
changeling unleash --diff "origin/$GITHUB_BASE_REF"
```

The checkout must include the history of the base branch.
For GitHub Actions, see [Test only the changes of a pull request](../../ci/github-action.md#test-only-the-changes-of-a-pull-request).

### Dry run

:material-flag:`--dry-run`/`-d` · :material-sign-direction: Default: false

Finds and reports the mutants, but does not run the tests of each mutant.
The coverage run still runs the tests of the module, because the report needs the coverage of each mutant.
A dry run does not assess percentage thresholds or result count limits.

```shell
changeling unleash --dry-run
```

### Statuses output

:material-flag: `--output-statuses`/`-S` · :material-sign-direction: Default: empty (show all)

Prints only the mutant lines with these statuses to the console. Give one [filter letter](#filter-letters) for each status.
The flag does not change the summary, the JSON output file, or the thresholds.
For an invalid letter, Changeling prints a warning and shows all the statuses.

#### Examples

##### Show only `LIVED` and `NOT COVERED`

```shell
changeling unleash --output-statuses "lc"
```

Output:

```text
       LIVED CONDITIONALS_BOUNDARY at aFolder/aFile.go:12:3
 NOT COVERED CONDITIONALS_BOUNDARY at aFolder/aFile.go:12:3
```

##### Filter out `SKIPPED` and `KILLED`

```shell
changeling unleash -S lctmvre
```

Output:

```text
       LIVED CONDITIONALS_BOUNDARY at aFolder/aFile.go:12:3
 NOT COVERED CONDITIONALS_BOUNDARY at aFolder/aFile.go:12:3
  NOT VIABLE CONDITIONALS_BOUNDARY at aFolder/aFile.go:12:3
   TIMED OUT CONDITIONALS_BOUNDARY at aFolder/aFile.go:12:3
```

#### Filter letters

The filter letters are in the [mutant statuses](#mutant-statuses) table: `l`, `c`, `t`, `m`, `k`, `v`, `s`, `r`, and `e`.

### Diff statuses output

:material-flag: `--output-diff-statuses` · :material-sign-direction: Default: empty (show no diff)

Prints a unified diff of the original and the mutated code for each printed mutant with these statuses.
Only `l` (`LIVED`) and `k` (`KILLED`) are valid, because only a mutant that ran has a result to compare.
For an invalid letter, Changeling prints a warning and shows no diff.

The flag works with `--output-statuses`.
A mutant that `--output-statuses` hides has no output: no status line and no diff.

#### Examples

##### Show diff for survived mutants

```shell
changeling unleash --output-diff-statuses l
```

Output:

```text
       LIVED CONDITIONALS_BOUNDARY at aFolder/aFile.go:12:3
       -x > y
       +x >= y
```

##### Show diff for both lived and killed mutants

```shell
changeling unleash --output-diff-statuses lk
```

### Extreme constant

:material-flag: `--extreme-constant` · :material-sign-direction: Default: `false`

Enables or disables the [EXTREME_CONSTANT](../../mutations/extreme_constant.md) mutation type.

```shell
changeling unleash --extreme-constant
```

### Extreme void

:material-flag: `--extreme-void` · :material-sign-direction: Default: `false`

Enables or disables the [EXTREME_VOID](../../mutations/extreme_void.md) mutation type.

```shell
changeling unleash --extreme-void
```

### Extreme zero

:material-flag: `--extreme-zero` · :material-sign-direction: Default: `false`

Enables or disables the [EXTREME_ZERO](../../mutations/extreme_zero.md) mutation type.

```shell
changeling unleash --extreme-zero
```

### HTML report

:material-flag: `--html-report` · :material-sign-direction: Default: empty

The file for the HTML report. When it is empty, Changeling writes no HTML report.
The report shows each file that has a mutant, with its source and the status of each mutant.
Each file's mutants are ordered by physical position and mutation type.
It uses the viewer of [mutation-testing-elements](https://github.com/stryker-mutator/mutation-testing-elements) and its report schema, version 2.

```shell
changeling unleash --html-report=changeling-report.html
```

Open the file in a web browser. The viewer is in the file, so the report needs no network access.
You can write the HTML report and the [JSON report](#output) in the same run. The JSON report does not change.

!!! warning "The report contains source code"
    The HTML report contains the full source of each file that has a mutant, with its comments.
    Protect the file as you protect the source code. Do not publish it as a public CI artifact if the source is private.

Changeling resolves a relative path from the current directory and does not create a directory.
Changeling writes a new file with access for its owner only, and replaces an existing file with it. On Windows, the file gets the access of its directory.
When the run has no mutants, Changeling does not write the file, and an old file stays.

If the path names the JSON report file or a source file of a mutant, the command fails with exit code 1.
The command also fails if the path is a symbolic link, a directory, or another file that is not a regular file.
It then writes no report file.
If Changeling cannot create or write the file, the command fails with exit code 1.

The top of the page shows the Changeling [test efficacy](#threshold-efficacy) and [mutant coverage](#threshold-mutant-coverage). The thresholds use these values.
The viewer shows its own mutation score. That score counts `TIMED OUT` mutants as detected and `NOT COVERED` mutants as not detected, so it can differ.

| Changeling status | Viewer status |
| --- | --- |
| `KILLED` | Killed |
| `LIVED` | Survived |
| `NOT COVERED` | No coverage |
| `NOT VIABLE` | Compile error |
| `TIMED OUT` | Timeout |
| `MEMORY ERROR` | Runtime error, with the Changeling status in its reason |
| `SKIPPED` | Ignored, with the Changeling status in its reason |
| `EQUIVALENT` | Ignored, with the Changeling status and the [annotation](../../equivalent-mutants.md) reason in its reason |
| `RUNNABLE` (dry run) | Pending |

The viewer shows the physical source position of each mutant. A `//line` directive does not change it.

### Include files

:material-flag: `--include-files` · :material-sign-direction: Default: empty

A Go regular expression. Changeling finds mutants only in files whose path matches it.
The path uses `/` and is relative to the scanned directory, without a leading `./`.
For a directory filter, use the `path` argument or an expression such as `^internal/engine/`.
[`--exclude-files`](#exclude-files) and the standard test, `testdata`, `vendor`, hidden-name, and nested-module exclusions still win.

```shell
changeling unleash --include-files '^store/cache\.go$'
```

Use the flag more than once to match any of several expressions.
Do not separate expressions with commas, because commas are part of Go regular expressions.

```shell
changeling unleash --include-files '^store/' --include-files '^cmd/unleash\.go$'
```

In `CHANGELING_UNLEASH_INCLUDE_FILES`, separate expressions with spaces.
Use the flag or `.changeling.yaml` when an expression contains whitespace.
An empty expression or an expression that does not compile stops the run before coverage with exit code 1.

Non-matching files have no mutants, so the [thresholds](#threshold-efficacy) score only the selected mutants.
When no mutant matches, Changeling skips the percentage thresholds, applies [`--min-assessed`](#min-assessed) unless [`--dry-run`](#dry-run) is set, writes no legacy [output file](#output), and writes an empty [`json-v1`](#output-format) file.
Coverage, package type loading, [test selection](#test-selection), and [cross-package testing](#cross-package-testing) still use their normal package scope.

### Include functions

:material-flag: `--include-functions` · :material-sign-direction: Default: empty

A Go regular expression. Changeling finds mutants only in functions and methods whose name matches it.
Names are case-sensitive. A free function uses `Name`, including each `init` declaration.
A method uses `Type.Name`, where `Type` is the base receiver type name without `*` or type parameters.
For example, `func (c *Cache[K, V]) Get()` has the name `Cache.Get`.

```shell
changeling unleash --include-files '^store/cache\.go$' --include-functions '^Cache\.Get$'
```

Use the flag more than once to match any of several expressions.
When you combine `--include-files` and `--include-functions`, a mutant must match both filters.

```shell
changeling unleash --include-functions '^Parse$' --include-functions '^Cache\.(Get|Put)$'
```

A selected function includes its body, its nested anonymous functions, and its [Descartes](#descartes) function mutants.
Anonymous functions have no separate target name.
When this filter is set, Changeling skips package-level variable initializers and declarations without a body.
Changeling still checks all `//changeling:` directives in each retained file.
[`--diff`](#diff) still marks mutants outside the changed lines as `SKIPPED`.

In `CHANGELING_UNLEASH_INCLUDE_FUNCTIONS`, separate expressions with spaces.
An empty expression or an expression that does not compile stops the run before coverage with exit code 1.
The [thresholds](#threshold-efficacy) score only the selected mutants.
When no mutant matches, Changeling skips the percentage thresholds, applies [`--min-assessed`](#min-assessed) unless [`--dry-run`](#dry-run) is set, writes no legacy [output file](#output), and writes an empty [`json-v1`](#output-format) file.

### Increment decrement

:material-flag: `--increment-decrement` · :material-sign-direction: Default: `true`

Enables or disables the [INCREMENT_DECREMENT](../../mutations/increment_decrement.md) mutation type.

```shell
changeling unleash --increment-decrement=false
```

### Integration mode

:material-flag:`--integration`/`-i` · :material-sign-direction: Default: false

In normal mode, Changeling runs only the tests of the package of the mutant. Each test run is then shorter.
Changeling does not see when a mutant in one package makes the tests of another package fail.
Usually, this is acceptable, because each package must have its own tests.

In integration mode, Changeling runs the tests of all the packages for each mutant.
Use it, for example, for integration or end-to-end tests in a different package.
Integration mode changes these settings:

- The coverage run uses all the packages of the module, not only the scanned directory.
- Each test run uses the fallback [timeout](#timeout-coefficient). The adaptive timeout does not apply.
- Changeling halves the [workers](#workers) and the [test CPU](#test-cpu) values that are more than 1.

Integration mode is usually much slower. The results can be different from normal mode.

```shell
changeling unleash --integration
```

### Invert assignments

:material-flag: `--invert-assignments` · :material-sign-direction: Default: `false`

Enables or disables the [INVERT_ASSIGNMENTS](../../mutations/invert_assignments.md) mutation type.

```shell
changeling unleash --invert-assignments
```

### Invert bitwise

:material-flag: `--invert-bitwise` · :material-sign-direction: Default: `false`

Enables or disables the [INVERT_BITWISE](../../mutations/invert_bitwise.md) mutation type.

```shell
changeling unleash --invert-bitwise
```

### Invert bitwise assignments

:material-flag: `--invert-bwassign` · :material-sign-direction: Default: `false`

Enables or disables the [INVERT_BWASSIGN](../../mutations/invert_bitwise_assignments.md) mutation type.

```shell
changeling unleash --invert-bwassign
```

### Invert logical operators

:material-flag: `--invert-logical` · :material-sign-direction: Default: `false`

Enables or disables the [INVERT_LOGICAL](../../mutations/invert_logical.md) mutation type.

```shell
changeling unleash --invert-logical
```

### Invert loop control

:material-flag: `--invert-loopctrl` · :material-sign-direction: Default: `false`

Enables or disables the [INVERT_LOOPCTRL](../../mutations/invert_loop.md) mutation type.

```shell
changeling unleash --invert-loopctrl
```

### Invert negatives

:material-flag: `--invert-negatives` · :material-sign-direction: Default: `true`

Enables or disables the [INVERT_NEGATIVES](../../mutations/invert_negatives.md) mutation type.

```shell
changeling unleash --invert-negatives=false
```

### Output

:material-flag: `--output`/`-o` · :material-sign-direction: Default: empty

The file for the JSON report. When it is empty, Changeling writes no file.
Changeling resolves a relative path from the current directory.
Changeling writes a new file and replaces an existing file with it.
If the path is a symbolic link, a directory, or another file that is not a regular file, the command fails with exit code 1.
If Changeling cannot create or write the file, the command fails with exit code 1.

The configuration file of the project can set this path and the [HTML report](#html-report) path to any location.
Changeling trusts the configuration file of the project, as it trusts the tests of the project that it runs.
[`--output-format`](#output-format) selects the JSON format (`json` by default, or `json-v1`).
With the default `json` format, Changeling writes no file when the run finds no mutants, and an old file stays.
With `json-v1`, Changeling writes a fresh empty report when the run finds no mutants.
Cancelled or failed runs write no report in either format, so tools must check the process exit code.

```shell
changeling unleash --output=output.json
```

The file has one JSON object on one line. This example is formatted for reading:

```json
{
  "go_module": "example.com/quickstart",
  "files": [
    {
      "file_name": "discount.go",
      "mutations": [
        {"type": "CONDITIONALS_BOUNDARY", "status": "LIVED", "line": 6, "column": 11, "end_line": 6, "end_column": 13},
        {"type": "CONDITIONALS_NEGATION", "status": "KILLED", "line": 6, "column": 11, "end_line": 6, "end_column": 13},
        {"type": "ARITHMETIC_BASE", "status": "KILLED", "line": 7, "column": 16, "end_line": 7, "end_column": 17},
        {"type": "ARITHMETIC_BASE", "status": "KILLED", "line": 7, "column": 23, "end_line": 7, "end_column": 24}
      ]
    }
  ],
  "test_efficacy": 75,
  "mutations_coverage": 100,
  "mutants_total": 4,
  "mutants_killed": 3,
  "mutants_lived": 1,
  "mutants_not_viable": 0,
  "mutants_not_covered": 0,
  "mutants_equivalent": 0,
  "elapsed_time": 0.43,
  "mutator_statistics": {
    "arithmetic_base": 2,
    "conditionals_boundary": 1,
    "conditionals_negation": 1
  }
}
```

| Field | Value |
| --- | --- |
| `go_module` | The module path. |
| `files` | Each file with mutants, ordered by physical file. `file_name` is relative to the scanned directory. When `//line` directives create display groups, each group is ordered by its earliest physical mutant. |
| `mutations` | Each mutant of the file, ordered by physical position and mutation type: `type`, `status`, and its [range](#mutant-range-in-the-report) in `line`, `column`, `end_line`, and `end_column`. A mutant with an [equivalent annotation](../../equivalent-mutants.md) also has `equivalent_reason`. |
| `test_efficacy` | The [test efficacy](#threshold-efficacy) as a percentage. |
| `mutations_coverage` | The [mutant coverage](#threshold-mutant-coverage) as a percentage. |
| `mutants_total` | The sum of the killed, lived, and not viable mutants. |
| `mutants_killed`, `mutants_lived`, `mutants_not_viable`, `mutants_not_covered`, `mutants_equivalent` | The number of mutants with each status. |
| `elapsed_time` | The time of the mutant tests, in seconds. |
| `mutator_statistics` | The number of mutants of each mutation type, with all statuses. A type without mutants is not in the object. |

#### Mutant range in the report

`line` and `column` give the start of the source text that the mutant changes. `end_line` and `end_column` give the position immediately after it.
Columns count bytes from the start of the line, and the first column is 1.

| Mutant | Range |
| --- | --- |
| An operator | Only the operator. For example, the `>=` in column 11 ends at column 13. |
| A `break` or `continue` | Only the keyword, without the label. |
| An [extreme mutation](../../mutations/index.md#descartes-extreme-mutations) of a function | The full function, from the `func` keyword to the closing brace. |

A `//line` directive changes the reported position in the default `json` format.
When a directive in a function puts its end in a different file or before its start, `end_line` and `end_column` are 0.

### Output format

:material-flag: `--output-format` · :material-sign-direction: Default: `json`

Selects the JSON format written to [`--output`](#output).
The allowed values are `json` (the default legacy format) and `json-v1`.
Changeling stops before coverage with exit code 1 when the format is unknown or when `json-v1` has no `--output` path.

```shell
changeling unleash --output=report.json --output-format=json-v1
```

`json-v1` conforms to the [JSON report v1 schema](../../../schema/report-v1.json) (`schema_version: 1`).
Changeling writes `json-v1` files with owner-only access (`0600` before `umask` on Unix; inherited directory ACLs on Windows).
Before Changeling writes `json-v1`, it rejects symbolic links, non-regular files, and aliases of `--html-report`.
It also rejects reported source files, `go.mod`, `go.sum`, and existing `.go` files, including on empty runs.
When a successful run selects zero mutants, Changeling replaces `--output` with a fresh empty `json-v1` report.

| Field | Value |
| --- | --- |
| `schema_version` | Always `1` for `json-v1`. |
| `go_module` | The declared module path from `go.mod`. |
| `elapsed_seconds` | Total discovery and execution time, in seconds. |
| `scope` | Effective selection and requested execution modes: module-relative `scan_dir`, `include_files`, `include_functions`, `exclude_files`, enabled `mutation_types`, `diff`, `tags`, `cover_packages`, `dry_run`, `descartes`, `integration`, `schemata`, `test_selection`, and `cross_package`. |
| `assessment` | Quality-gate result: `state` (`passed`, `failed`, or `not_assessed`), fixed `reason`, `test_efficacy_percent`, `mutations_coverage_percent`, and configured `thresholds`. |
| `counts` | Explicit counts for all statuses (`killed`, `lived`, `not_covered`, `timed_out`, `memory_error`, `not_viable`, `skipped`, `equivalent`, `runnable`) and `total`. |
| `mutants` | Ordered mutant records. Empty runs emit `[]`. |

#### Assessment states and reason codes

Changeling writes the `json-v1` file before it exits with a threshold or result-limit failure (exit codes 10, 11, and 12).
The `assessment` object records only the overall percentage thresholds (`--threshold-efficacy` and `--threshold-mcover`).
It can report `passed` even when a [scoped threshold](#threshold-scope) fails (exit code 10 or 11) or a count limit fails (exit code 12).
Tools must check the process exit code for the complete gate result.
The `counts` object gives every status count, so consumers can compute assessed mutants as `killed + lived`.

| `state` | `reason` | Condition |
| --- | --- | --- |
| `passed` | `thresholds_met` | At least one threshold is above `0`, and the run meets all active thresholds. |
| `passed` | `no_thresholds_configured` | The run is assessed, and both thresholds are `0`. |
| `failed` | `efficacy_below_threshold` | Test efficacy is below `--threshold-efficacy` (exit code 10). |
| `failed` | `mutations_coverage_below_threshold` | Mutant coverage is below `--threshold-mcover` (exit code 11). |
| `not_assessed` | `empty_selection` | Zero mutants matched (`test_efficacy_percent` and `mutations_coverage_percent` are `null`). |
| `not_assessed` | `dry_run` | `--dry-run` is active (`test_efficacy_percent` is `null`). |
| `not_assessed` | `only_skipped_or_equivalent` | Every selected mutant is `SKIPPED` or `EQUIVALENT`. |

#### Mutant records and persistent IDs

Each object in `mutants` has these fields:

| Field | Value |
| --- | --- |
| `id` | Persistent SHA-256 identifier (`gremlins-mutant-v1:<hex>`). |
| `type` | Public mutation type name. |
| `file` | Slash-separated physical file path relative to the module root. `//line` directives do not change it. |
| `function` | Containing function (`Name`) or method (`Type.Method`), or `null` outside a function declaration. |
| `range` | Physical coordinates (`//line` ignored): one-based `start_line`, `start_column`, `end_line`, `end_column` (byte columns, exclusive end) and zero-based `start_offset`, `end_offset`. |
| `status` | Public Changeling [mutant status](#mutant-statuses). |
| `execution_method` | Actual runner used: `go_test` (including schemata fallbacks), `schemata`, or `none`. |
| `elapsed_seconds` | Measured duration of the mutant test process (including build time on `go_test`), or `null` when `execution_method` is `none`. |
| `test_selection` | `mode` (`selected`, `whole_suites`, `not_run`, or `unknown`), final `packages` scope, and selected `tests` names. |
| `edit` | Optional object added only with [`--output-edit-text`](#output-edit-text). |

Default `json-v1` records omit full source code, unified diffs, child test output, host paths, and free-text annotation reasons.

Changeling derives `id` from the module path, module-relative physical file, original byte range, original range SHA-256, mutation type, and semantic edit.
The ID stays the same across worker completion order, scan subdirectories, and test-only edits.
Different mutation types or edits at one source site have different IDs.
The ID changes when edits change the module path, physical file path, production byte offsets, original range bytes, or mutation edit.

#### Populated json-v1 example

```json
{
  "schema_version": 1,
  "go_module": "example.com/quickstart",
  "elapsed_seconds": 0.42,
  "scope": {
    "scan_dir": ".",
    "include_files": [],
    "include_functions": [],
    "exclude_files": [],
    "mutation_types": [
      "ARITHMETIC_BASE",
      "CONDITIONALS_BOUNDARY",
      "CONDITIONALS_NEGATION"
    ],
    "diff": "",
    "tags": [],
    "cover_packages": [],
    "dry_run": false,
    "descartes": false,
    "integration": false,
    "schemata": true,
    "test_selection": true,
    "cross_package": false
  },
  "assessment": {
    "state": "passed",
    "reason": "thresholds_met",
    "test_efficacy_percent": 100,
    "mutations_coverage_percent": 100,
    "thresholds": {
      "efficacy_percent": 80,
      "mutations_coverage_percent": 80
    }
  },
  "counts": {
    "total": 2,
    "killed": 2,
    "lived": 0,
    "not_covered": 0,
    "timed_out": 0,
    "memory_error": 0,
    "not_viable": 0,
    "skipped": 0,
    "equivalent": 0,
    "runnable": 0
  },
  "mutants": [
    {
      "id": "gremlins-mutant-v1:8c70a35cd2626d4aec3b0d4d2a9bcb3b5ac6b171e05ac7ab1110f1f7e8a1b1a7",
      "type": "CONDITIONALS_BOUNDARY",
      "file": "discount.go",
      "function": "Price",
      "range": {
        "start_line": 6,
        "start_column": 11,
        "start_offset": 72,
        "end_line": 6,
        "end_column": 13,
        "end_offset": 74
      },
      "status": "KILLED",
      "execution_method": "schemata",
      "elapsed_seconds": 0.003,
      "test_selection": {
        "mode": "selected",
        "packages": [
          "example.com/quickstart"
        ],
        "tests": [
          "example.com/quickstart.TestPrice"
        ]
      }
    },
    {
      "id": "gremlins-mutant-v1:3e5a9574e162ca602efaa6f51109c3b659344903f039c576e57a0d2d70b7db50",
      "type": "CONDITIONALS_NEGATION",
      "file": "discount.go",
      "function": "Price",
      "range": {
        "start_line": 6,
        "start_column": 11,
        "start_offset": 72,
        "end_line": 6,
        "end_column": 13,
        "end_offset": 74
      },
      "status": "KILLED",
      "execution_method": "schemata",
      "elapsed_seconds": 0.002,
      "test_selection": {
        "mode": "selected",
        "packages": [
          "example.com/quickstart"
        ],
        "tests": [
          "example.com/quickstart.TestPrice"
        ]
      }
    }
  ]
}
```

#### Empty json-v1 example

```json
{
  "schema_version": 1,
  "go_module": "example.com/quickstart",
  "elapsed_seconds": 0.01,
  "scope": {
    "scan_dir": "internal/store",
    "include_files": [],
    "include_functions": [
      "^Archive$"
    ],
    "exclude_files": [],
    "mutation_types": [
      "ARITHMETIC_BASE"
    ],
    "diff": "origin/dev",
    "tags": [],
    "cover_packages": [],
    "dry_run": false,
    "descartes": false,
    "integration": false,
    "schemata": false,
    "test_selection": false,
    "cross_package": false
  },
  "assessment": {
    "state": "not_assessed",
    "reason": "empty_selection",
    "test_efficacy_percent": null,
    "mutations_coverage_percent": null,
    "thresholds": {
      "efficacy_percent": 80,
      "mutations_coverage_percent": 80
    }
  },
  "counts": {
    "total": 0,
    "killed": 0,
    "lived": 0,
    "not_covered": 0,
    "timed_out": 0,
    "memory_error": 0,
    "not_viable": 0,
    "skipped": 0,
    "equivalent": 0,
    "runnable": 0
  },
  "mutants": []
}
```

### Output edit text

:material-flag: `--output-edit-text` · :material-sign-direction: Default: `false`

Adds an `edit` object to each mutant record in [`--output-format=json-v1`](#output-format).
This flag requires [`--output`](#output) and `--output-format=json-v1`; other combinations stop before coverage with exit code 1.

```shell
changeling unleash --output=report.json --output-format=json-v1 --output-edit-text
```

The `edit` object contains `kind`, `original` (the original bytes in `range`), and `replacement`:

| `kind` | Meaning |
| --- | --- |
| `replace_token` | Replaces the operator or keyword in `original` with the `replacement` token (for example, `>=` to `>`). |
| `double_negation` | Rewrites the unary `!` operator (`original: "!"`) to `!!` (`replacement: "!!"`). |
| `add_return` | Inserts the `replacement` return statement (for example, `return 0, nil`) at the start of the function body in `original`. |

!!! warning "Edit text contains source code"
    For extreme function mutations (`add_return`), `original` holds the full function declaration text.
    Protect a report generated with `--output-edit-text` as source code.

### Remove self-assignments

:material-flag: `--remove-self-assignments` · :material-sign-direction: Default: `false`

Enables or disables the [REMOVE_SELF_ASSIGNMENTS](../../mutations/remove_self_assignments.md) mutation type.

```shell
changeling unleash --remove-self-assignments
```

### Schemata

:material-flag: `--schemata` · :material-sign-direction: Default: `false`

Builds the test binary of each package once, with all the mutants that Changeling can place in it (mutant schemata).
Each placed mutant then runs that binary in a copy of the module.
The environment variable `CHANGELING_MUTANT` gives the id of the mutant to the binary.
A mutant does not pay the build of a test binary, so a run with many mutants is faster.

```shell
changeling unleash --schemata
```

Changeling builds the test binaries before the mutants run:

1. It changes each mutation site of the packages to a test of the active mutant.
   It then checks that the packages build.
2. It builds the test binary of each package with `go test -c`, within the fallback [timeout](#timeout-coefficient).
   It tries a build again once when a timeout, a signal, or a lack of memory stops it.
3. It runs each test binary once without a mutant, in a copy of the module. A failed run gets one more try.

A mutant that Changeling cannot place runs with `go test`, as without `--schemata`.
For example, Changeling does not place the mutants of a package that does not build with the changed sites.
It also does not place the mutants of a package whose test binary fails without a mutant.
At the start of the mutant runs, Changeling logs the number of placed mutants and the number of mutants that run with `go test`.
A dry run, [integration mode](#integration-mode), and [cross-package testing](#cross-package-testing) do not use `--schemata`.

A placed mutant gets the same status as with `go test`, with these exceptions:

- A test that starts a child process with its own environment, without `CHANGELING_MUTANT`, runs the child without the mutant.
- A test that reads the source files of its package reads the original source.
- A placed mutant runs in a helper function or in a copy of its function. A test that checks stack frames or function names can see a difference.
- The [adaptive timeout](#timeout-safety-margin) of a placed mutant uses the runs of the test binary, which do not include a build.

To examine a schema build, set the environment variable `CHANGELING_SCHEMATA_KEEP` to a directory.
Changeling then copies the test binaries, the changed source files, and an `index.json` file into it.
`index.json` gives the id, the position, and the type of each placed mutant.

### Tags

:material-flag: `--tags`/`-t` · :material-sign-direction: Default: empty

A comma-separated list of build tags. Changeling gives them to the `go` commands.
The mutants of a file that the tags exclude from the build are `SKIPPED`.

```shell
changeling unleash --tags "tag1,tag2"
```

### Test CPU

:material-flag: `--test-cpu` · :material-sign-direction: Default: `0`

!!! tip
    To tune this flag, see [Workers](workers.md).

The number of CPUs for each test run. Changeling gives it to the `-cpu` flag of `go test`, which sets `GOMAXPROCS` for the tests.
`0` does not set the flag.
In [integration mode](#integration-mode), Changeling halves a value that is more than 1.
A negative value is not valid.

```shell
changeling unleash --test-cpu=1
```

### Test selection

:material-flag: `--test-selection` · :material-sign-direction: Default: `false`

Runs only the tests that execute the mutant, not all the tests of its package.
With [`--cross-package`](#cross-package-testing), these tests can also be in the dependent packages.

```shell
changeling unleash --test-selection
```

A Go coverage profile does not show which test executed a block. Thus Changeling makes a test map before the mutants run:

1. It builds the test binary of each package once with `go test -c`, with coverage of the package.
   With `--cross-package`, it builds the binaries of all the packages of the module, with coverage of the scanned packages.
2. It runs each test of each binary alone, and keeps the coverage profile of the test.

The test map adds to the coverage of the coverage run, so a mutant that a test of the map executes is covered.
The `go test` command of a mutant gets a `-run` pattern with the tests that execute the mutant.
With [`--schemata`](#schemata), the test binary of a placed mutant gets the same pattern.

When a mutant lives, the report gives the tests that ran:

```text
       LIVED CONDITIONALS_BOUNDARY at vm/vm.go:6:10
         not caught by: example.com/vm.TestSize, example.com/vm.TestClamp
```

A mutant runs all the tests of its packages in these cases:

- The test map does not have all the tests of a package of the run. For example, a test failed, or a test binary did not build.
- No test of the map executes the mutant.
- The `-run` pattern is longer than 16 KiB.

When the `go test` command is longer than 24 KiB, the mutant runs `./...` from the module root with the same `-run` pattern.
[Integration mode](#integration-mode) ignores this flag.

#### Test map cache

Changeling keeps the test map in the `changeling/testmap` directory of the user cache directory, in one file for each module directory.
A later run uses the map of a package again only when these items did not change:

- The build ID of the test binary. The Go command calculates it from the source of the package and of all its dependencies.
- The files in the module that the tests opened or examined, and the environment variables that the tests read.
  Each test binary records these inputs in its test log, as for the cache of `go test`.

Changeling maps a package again on each run when its tests do not write a test log.

[//]: # (@formatter:off)
!!! warning
    The cache does not see all inputs. It does not see a file outside the module, or a read in `TestMain` before `m.Run`.
    It does not see a file or a variable that a child process of a test reads.
    It also does not see state outside the computer, such as a database, a clock, or the network.
    A test whose coverage depends on these inputs can keep an old map. To make a new map, remove the cache directory.

[//]: # (@formatter:on)

### Threshold efficacy

:material-flag: `--threshold-efficacy` · :material-sign-direction: Default: 0

The minimum test efficacy, as a percentage from 0 to 100.
When the test efficacy is less than this value, Changeling exits with code 10.
`0` disables the check.

The test efficacy is `KILLED / (KILLED + LIVED) × 100`. It shows how well the tests detect the covered mutants.
The calculation uses only the `KILLED` and `LIVED` mutants. It does not count [`EQUIVALENT`](../../equivalent-mutants.md) mutants.
When no mutant is `KILLED`, the test efficacy is 0.

Changeling does not assess percentage thresholds in a dry run, on an empty selection, or when all the mutants are `SKIPPED` or `EQUIVALENT`.
Result count limits still apply outside dry runs; see [`--min-assessed`](#min-assessed).
When a non-dry run ends with zero `KILLED` and zero `LIVED` mutants, Changeling prints `No mutants were assessed (KILLED + LIVED: 0).`.

```shell
changeling unleash --threshold-efficacy 80
```

### Threshold mutant coverage

:material-flag: `--threshold-mcover` · :material-sign-direction: Default: 0

The minimum mutant coverage, as a percentage from 0 to 100.
When the mutant coverage is less than this value, Changeling exits with code 11.
`0` disables the check.

The mutant coverage is `(KILLED + LIVED) / (KILLED + LIVED + NOT COVERED) × 100`. It shows how many mutants the tests cover.
In a dry run, the mutant coverage is `RUNNABLE / (RUNNABLE + NOT COVERED) × 100`.
The calculation uses only the statuses in the formula. It does not count `SKIPPED` and [`EQUIVALENT`](../../equivalent-mutants.md) mutants.

```shell
changeling unleash --threshold-mcover 80
```

### Threshold scope

:material-flag: `--threshold-scope` · :material-sign-direction: Default: empty list

Sets a minimum efficacy or mutant coverage for an exact package import path or a qualified function (`Name` or `Type.Method`).
Repeat the flag for multiple rules. Each rule has this form:

```text
<package-import-path>[#<Function-or-Type.Method>]=<efficacy|mutant-coverage>:<minimum>
```

`<minimum>` is a finite percentage from `0` to `100`. `0` disables that rule.
Scoped rules use the same efficacy and mutant coverage formulas as [`--threshold-efficacy`](#threshold-efficacy) and [`--threshold-mcover`](#threshold-mutant-coverage).
They do not change which mutants Changeling discovers or runs.
With [`--diff`](#diff) or file/function filters, each rule checks only the mutants selected by that run.

An active rule matches exact package import paths (derived from `go.mod` and module-relative file paths), never prefixes or subpackages.
Package initializers match only package scopes. Methods normalize pointer and generic receivers to `Type.Method`, and closures belong to their enclosing declaration.
If an active rule matches no mutants, Changeling reports `no matching mutants` and fails with that metric's exit code (`10` for `efficacy`, `11` for `mutant-coverage`).
Dry runs skip all scoped gates. A scope whose matching mutants are all `SKIPPED` or `EQUIVALENT` reports `not assessed` and passes.

Changeling prints every scoped result alongside the overall summary.
If several gates fail, exit code precedence is `10` (efficacy), then `11` (mutant coverage), then `12` (result count limits), and the error message names every failing scope and limit.
The [`json-v1`](#output-format) `assessment` field still records only the overall percentage thresholds.
Check the process exit code and diagnostics for scoped failures.
CLI flag values and `CHANGELING_UNLEASH_THRESHOLD_SCOPES` are visible in process arguments and the inherited environment of target tests, so use only package and function identifiers.

In `.changeling.yaml`, set `unleash.threshold.scopes`.
In environment variables, set `CHANGELING_UNLEASH_THRESHOLD_SCOPES` to a space-separated list.
A higher-precedence list replaces a lower-precedence list.

```yaml
unleash:
  threshold:
    scopes:
      - "example.com/app/payments=mutant-coverage:90"
      - "example.com/app/payments#Authorize=efficacy:95"
```

### Max timeouts

:material-flag: `--max-timeouts` · :material-sign-direction: Default: `-1` (disabled)

The maximum number of `TIMED OUT` mutants allowed in a non-dry run.
When the count is greater than this value, Changeling exits with code 12.
Equality passes.
`-1` disables the check. `0` fails if any mutant times out.
A value below `-1` is not valid.

In `.changeling.yaml`, set `unleash.threshold.max-timeouts`.
In environment variables, set `CHANGELING_UNLEASH_THRESHOLD_MAX_TIMEOUTS`.

```shell
changeling unleash --max-timeouts 0
```

### Max memory errors

:material-flag: `--max-memory-errors` · :material-sign-direction: Default: `-1` (disabled)

The maximum number of `MEMORY ERROR` mutants allowed in a non-dry run.
When the count is greater than this value, Changeling exits with code 12.
Equality passes.
`-1` disables the check. `0` fails if any mutant exceeds its memory limit.
A value below `-1` is not valid.

In `.changeling.yaml`, set `unleash.threshold.max-memory-errors`.
In environment variables, set `CHANGELING_UNLEASH_THRESHOLD_MAX_MEMORY_ERRORS`.

```shell
changeling unleash --max-memory-errors 0
```

### Max not viable

:material-flag: `--max-not-viable` · :material-sign-direction: Default: `-1` (disabled)

The maximum number of `NOT VIABLE` mutants allowed in a non-dry run.
When the count is greater than this value, Changeling exits with code 12.
Equality passes.
`-1` disables the check. `0` fails if any mutant fails to build.
A value below `-1` is not valid.

In `.changeling.yaml`, set `unleash.threshold.max-not-viable`.
In environment variables, set `CHANGELING_UNLEASH_THRESHOLD_MAX_NOT_VIABLE`.

```shell
changeling unleash --max-not-viable 0
```

### Min assessed

:material-flag: `--min-assessed` · :material-sign-direction: Default: `0` (disabled)

The minimum number of assessed mutants (`KILLED` plus `LIVED`) required in a non-dry run.
`TIMED OUT`, `MEMORY ERROR`, `NOT VIABLE`, `NOT COVERED`, `SKIPPED`, `EQUIVALENT`, and `RUNNABLE` mutants do not count as assessed.
When `KILLED + LIVED` is less than this value, Changeling exits with code 12.
Equality passes.
`0` disables the check. A negative value is not valid.

This limit applies to empty selections and runs where all mutants are `SKIPPED` or `EQUIVALENT`.
Dry runs skip it.

In `.changeling.yaml`, set `unleash.threshold.min-assessed`.
In environment variables, set `CHANGELING_UNLEASH_THRESHOLD_MIN_ASSESSED`.

```shell
changeling unleash --min-assessed 10
```

### Timeout coefficient

:material-flag: `--timeout-coefficient` · :material-sign-direction: Default: `0` (uses `5`)

!!! tip
    To tune this flag, see [Workers](workers.md).

The coefficient that multiplies the time of the coverage run to give the fallback timeout of each test run.
With a [coverage profile](#coverage-profile), the time is the value of [`--coverage-elapsed`](#coverage-elapsed).
`0` uses the default coefficient of `5`. A negative value is not valid.

Changeling uses a minimum base time of 1 second before it applies the coefficient, so a very fast coverage run still gives a usable timeout. For example:

- The coverage run takes 500 ms. The timeout is max(500 ms, 1 s) × 5 = 5 seconds.
- The coverage run takes 2 s. The timeout is 2 s × 5 = 10 seconds.

A package uses the fallback timeout until one of its test runs passes.
After that, the package uses an adaptive timeout. See [timeout safety margin](#timeout-safety-margin).
In [integration mode](#integration-mode), every test run uses the fallback timeout.

```shell
changeling unleash --timeout-coefficient=10
```

### Timeout safety margin

:material-flag: `--timeout-safety-margin` · :material-sign-direction: Default: `0` (uses `2`)

The multiplier of the longest passing test run of a package that gives the adaptive timeout of that package.
`0` uses the default margin of `2`. A negative value is not valid.

When the tests of a mutant pass (`LIVED`), Changeling records the time of that test run for the package.
It keeps the longest recorded time of each package.
A later test run in that package uses this time, multiplied by the margin, as its timeout.
Changeling uses a minimum of 1 second before it applies the margin.
The adaptive timeout is never longer than the fallback timeout.
For example, with a fallback timeout of 300 seconds and the default margin:

- The longest passing run takes 100 ms. The timeout is max(100 ms, 1 s) × 2 = 2 seconds.
- The longest passing run takes 45 s. The timeout is 45 s × 2 = 90 seconds.

A `KILLED`, `NOT VIABLE`, `TIMED OUT`, or `MEMORY ERROR` test run records no time.
A failing test run can stop early, so its time does not show the time of all the tests.
A package with no passing test run keeps the fallback timeout.
Changeling keeps the recorded times only during one run.

Outside [integration mode](#integration-mode), Changeling runs `go test` with `-count=1`, so a cached test result does not give a time.

A shorter timeout stops a mutant that does not end sooner.
It does not change the time of a test run that completes.
On a busy machine, a test run can take longer than its recorded time.
If you see more `TIMED OUT` mutants, increase the margin.
A very large margin gives the fallback timeout to every test run.

```shell
changeling unleash --timeout-safety-margin=3
```

### Minimum timeout

:material-flag: `--timeout-min` · :material-sign-direction: Default: empty (no minimum)

The shortest timeout of each test run.
Write it as a Go duration with a unit, for example `30s` or `1m30s`.
An empty value or `0` sets no minimum. A negative value or a number without a unit is not valid.

The minimum applies to the fallback timeout and to the adaptive timeout.
It also applies in [integration mode](#integration-mode) and to the test binary builds of [schemata](#schemata).
If the fallback or the adaptive timeout is shorter than the minimum, the test run uses the minimum.

The fallback and the adaptive timeouts come from test runs that pass.
A mutant can make a test wait, for example for a deadline or a timer, that a passing test run does not have.
In a fast package, such a mutant can show `TIMED OUT` although it does not hang.
Set a minimum that is longer than the longest such wait in your tests.

```shell
changeling unleash --timeout-min=30s
```

### Memory budget

:material-flag: `--memory-budget` · :material-sign-direction: Default: empty (uses the smaller of `1G` and half of the available memory)

The memory that all the mutant test runs can use together.
Write it as a positive byte count with an optional binary unit: `K`, `M`, `G`, or `T`.
For example, `2G` is 2 GiB. Changeling rejects other values before it starts the tests.

In a cgroup, the available memory is the smaller of the system value and the free memory of the cgroup.

Changeling gives each mutant test run a memory limit of two times the peak memory of the largest process of the coverage run.
With a [coverage profile](#coverage-profile), the peak memory is the value of [`--coverage-peak-memory`](#coverage-peak-memory).
The limit is never larger than the budget.
Each test run reserves its limit from the budget before it starts.
When the budget has no free memory, a worker waits until another test run completes.

A watchdog measures the total memory of the test run every 50 ms.
This total includes the `go` command, the compiler, the linker, and the test binary.
On Linux and macOS, the watchdog measures the resident memory.
On Windows, it measures the peak committed memory of the job object.
When the total is more than the limit, Changeling stops the test run and reports the mutant as `MEMORY ERROR`.
The memory can go above the limit between two measurements.
The budget does not apply to the coverage run.

```shell
changeling unleash --memory-budget=2G
```

!!! note "Result consistency"
    The number of killed, lived, and timed-out mutants can change by a small number between runs. These are some causes:

    - **Race conditions**: Mutants can add or remove race conditions that change between runs.
    - **Timing-sensitive tests**: Tests of timeouts, concurrency, or I/O timing.
    - **System variations**: CPU scheduling, system load, and other operating system factors.

    Large variations, or results that become worse on each run, can show a problem.

### Workers

:material-flag: `--workers` · :material-sign-direction: Default: `0`

!!! tip
    To tune this flag, see [Workers](workers.md).

The number of mutants that Changeling tests at the same time.
`0` uses the number of logical CPUs. A negative value is not valid.
In [integration mode](#integration-mode), Changeling halves a value that is more than 1.
The [memory budget](#memory-budget) can also make a worker wait.

```shell
changeling unleash --workers=4
```
