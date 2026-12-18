# Changeling

Changeling is a fork of [Gremlins](https://github.com/go-gremlins/gremlins).
Thank you to the Gremlins maintainers and contributors, who wrote the original tool.

[![CI](https://img.shields.io/github/actions/workflow/status/OpenRAE/changeling/ci.yml?branch=dev&logo=github)](https://github.com/OpenRAE/changeling/actions/workflows/ci.yml)

Changeling is a mutation testing tool for Go.
It makes small changes to a copy of the code and runs the tests against each change.
A change is a mutant. If all the tests pass with a mutant, the tests do not detect that change.

## Install

Changeling needs Go 1.26 or later.

```shell
go install github.com/OpenRAE/changeling/cmd/changeling@latest
```

Each [release](https://github.com/OpenRAE/changeling/releases) has binaries for Linux, macOS, and Windows.

## Use

Run this command in a Go module. The tests of the module must pass.

```shell
changeling unleash
```

To test only the code that changed since the merge base with a branch, use `--diff`:

```shell
changeling unleash --diff origin/main
```

The report gives a status for each mutant. These are three of the statuses:

| Status | Meaning |
| --- | --- |
| `KILLED` | A test failed with the mutant. |
| `LIVED` | All the tests passed with the mutant. |
| `NOT COVERED` | The tests do not run the code of the mutant. Changeling does not test it. |

## Limits

- A run on a large module can take hours.
- The tests run with your user permissions. The copy of the module is not a sandbox.
- During 0.x development, flags and configuration can change between minor releases. For automated builds, use a specific release.

## Documentation

See the [documentation site](https://openrae.github.io/changeling/) for the tutorial, the how-to guides, and the reference.

## Contributing

Follow the [contributor guide](docs/CONTRIBUTING.md) and the [Code of Conduct](CODE_OF_CONDUCT.md).
For security problems, follow the [private reporting procedure](SECURITY.md).

## License

The source code has the [Apache 2.0 License](LICENSE).
The documentation has the [CC BY-SA 4.0 License](https://creativecommons.org/licenses/by-sa/4.0/).
