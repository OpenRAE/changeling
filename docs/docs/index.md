# Changeling

Changeling is a mutation testing tool for Go.
It is a fork of [Gremlins](https://github.com/go-gremlins/gremlins).
Thank you to the Gremlins maintainers and contributors, who wrote the original tool.

Changeling makes small changes to a copy of the code and runs the tests against each change.
A change is a mutant. If all the tests pass with a mutant, the tests do not detect that change.

## Start

- [Run your first mutation test](quick-start.md).
- [Install Changeling](install.md).
- [Set up continuous integration](usage/ci/github-action.md) or [run in a container](usage/ci/docker.md).

## Reference

- [Commands](usage/commands/index.md)
- [Configuration keys](usage/configuration.md)
- [Mutation types](usage/mutations/index.md)

[Coverage](usage/coverage.md) explains how Changeling selects the mutants to test.

## Limits

- A run on a large module can take hours.
- The tests run with your user permissions. The copy of the module is not a sandbox.
- During 0.x development, flags and configuration can change between minor releases.
  For automated builds, use a specific [release](https://github.com/OpenRAE/changeling/releases).

## Contribute

See the [contributor guide](https://github.com/OpenRAE/changeling/blob/dev/docs/CONTRIBUTING.md).
For security problems, follow the [private reporting procedure](https://github.com/OpenRAE/changeling/blob/dev/SECURITY.md).
