# Configuration

You can configure Changeling with command flags, environment variables, and a configuration file.
When two sources set the same key, Changeling uses the value of the source with the higher precedence:

1. Command flags
2. Environment variables
3. The configuration file
4. The defaults

## Command flags

Flags have the highest precedence. Each flag has a configuration key.
For the flags of a command, see its [command reference](commands/index.md).

## Configuration files

The configuration file is a YAML file with the name `.changeling.yaml`.
The file is optional. If Changeling finds a file that it cannot read or parse, it stops with an error.

### Location

Changeling searches these locations in this order, and reads only the first file that it finds:

1. `./.changeling.yaml` (the current directory)
2. `.changeling.yaml` in the root of the Go module of the current directory
3. `/etc/changeling/.changeling.yaml` (not on Windows)
4. `$XDG_CONFIG_HOME/changeling/.changeling.yaml`
5. `$HOME/.changeling.yaml`

So a file in the project has precedence over a global file or a user file.
Changeling does not merge the values of two files.

[//]: # (@formatter:off)
!!! hint
    When `XDG_CONFIG_HOME` is not set, or is not an absolute path, Changeling uses `~/.config`.

[//]: # (@formatter:on)

### Override

The `--config` flag sets the configuration file. Changeling then does not search the locations above.

```shell
changeling unleash --config=myConfig.yaml
```

A value with a file extension is the file. If the file does not exist, Changeling stops with an error.
A value without an extension is a directory. Changeling searches only that directory for `.changeling.yaml`.
If the directory has no such file, Changeling uses no configuration file.

### Reference

This file sets all the keys to their defaults:

```yaml
silent: false
unleash:
  integration: false
  schemata: false
  test-selection: false
  cross-package: false
  dry-run: false
  descartes: false
  tags: ""
  coverpkg: ""
  coverage-profile: ""
  coverage-elapsed: ""
  coverage-peak-memory: ""
  output: ""
  output-format: "json"
  output-edit-text: false
  html-report: ""
  diff: ""
  output-statuses: ""
  output-diff-statuses: ""
  workers: 0 #(1)
  test-cpu: 0 #(2)
  timeout-coefficient: 0 #(3)
  timeout-safety-margin: 0 #(4)
  timeout-min: "" #(5)
  memory-budget: ""
  threshold: #(6)
    efficacy: 0
    mutant-coverage: 0
    scopes: [] #(7)
    max-timeouts: -1 #(8)
    max-memory-errors: -1 #(8)
    max-not-viable: -1 #(8)
    min-assessed: 0 #(9)
  exclude-files: [] #(10)
  include-files: [] #(11)
  include-functions: [] #(12)

mutants:
  arithmetic-base:
    enabled: true
  conditionals-boundary:
    enabled: true
  conditionals-negation:
    enabled: true
  increment-decrement:
    enabled: true
  invert-assignments:
    enabled: false
  invert-bitwise:
    enabled: false
  invert-bwassign:
    enabled: false
  invert-negatives:
    enabled: true
  invert-logical:
    enabled: false
  invert-loopctrl:
    enabled: false
  remove-self-assignments:
    enabled: false
  extreme-void:
    enabled: false
  extreme-zero:
    enabled: false
  extreme-constant:
    enabled: false

```

1. `0` uses the number of logical CPUs. A negative value is not valid.
2. `0` does not set the CPUs of each test run. A negative value is not valid.
3. `0` uses the default coefficient of `5`. A negative value is not valid.
4. `0` uses the default safety margin of `2`. A negative value is not valid.
5. An empty value or `0` sets no minimum. Other values must have a unit, for example `30s`. A negative value is not valid.
6. `0` disables a percentage threshold. A percentage threshold must be from `0` to `100`.
7. An empty list sets no scoped thresholds. Each item uses `<package>[#<Function-or-Type.Method>]=<efficacy|mutant-coverage>:<minimum>`.
8. `-1` disables a maximum count limit. `0` allows none of that status. A value below `-1` is not valid.
9. `0` disables the minimum assessed count (`KILLED` plus `LIVED`). A negative value is not valid.
10. An empty list excludes only the test files.
11. An empty list includes all non-test Go files in the scanned directory. An empty item is not valid.
12. An empty list includes all functions, methods, and package-level code. An empty item is not valid.

For the meaning of each key, see the flag with the same name in the [unleash reference](commands/unleash/index.md#flags).
The `threshold` keys are `--threshold-efficacy`, `--threshold-mcover`, `--threshold-scope`, `--max-timeouts`, `--max-memory-errors`, `--max-not-viable`, and `--min-assessed`.
Each `mutants` key is the flag of its [mutation type](mutations/index.md).

[//]: # (@formatter:off)
!!! tip
    You can validate the configuration file with the [JSON Schema](../schema/configuration.json), for example in your
    editor. Changeling does not read the schema. It checks the values itself when the command starts.

[//]: # (@formatter:on)

## Environment variables

An environment variable sets one configuration key.
The name is `CHANGELING_` and the key in upper case, with each `.` and `-` changed to `_`.

For example, this key:

```yaml
mutants:
  arithmetic-base:
    enabled: true
```

has this environment variable:

```shell
export CHANGELING_MUTANTS_ARITHMETIC_BASE_ENABLED=true
```

Changeling converts each value to the type of its key: boolean, integer, number, string, or list of strings.
For a list, separate the items with spaces. For example, `CHANGELING_UNLEASH_EXCLUDE_FILES="_mock.go$ ^gen/"`.
If a value does not convert, `unleash` stops with an error that names the configuration key.
This check also applies to values from flags and from the configuration file.
