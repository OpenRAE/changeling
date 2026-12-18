# ADR 0016: Rename the fork to Changeling

Status: Accepted when #313 merges.

This ADR replaces [ADR 0001](0001-module-path.md).
It also replaces the decisions of [ADR 0002](0002-binary-name-and-versions.md) about the binary name and the documentation site.

## Context

The fork used the name, the command, and the documentation site address of the upstream project.
Issue #313 gives the fork its own name, README, and documentation site.

## Decision

| Item | Old name | New name |
| --- | --- | --- |
| Repository | `OpenRAE/go-rae-gremlins` | `OpenRAE/changeling` |
| Module path | `github.com/OpenRAE/go-rae-gremlins` | `github.com/OpenRAE/changeling` |
| Command | `gremlins` | `changeling` |
| Configuration file | `.gremlins.yaml` | `.changeling.yaml` |
| Configuration directories | `/etc/gremlins`, `$XDG_CONFIG_HOME/gremlins` | `/etc/changeling`, `$XDG_CONFIG_HOME/changeling` |
| Environment variables | `GREMLINS_` | `CHANGELING_` |
| Source directives | `//gremlins:` | `//changeling:` |

- Changeling does not read the old names.
- The mutant ID prefix stays `gremlins-mutant-v1`. A new prefix changes each mutant ID.
- The copyright notices of the Gremlins authors stay in the source files.
- The documentation site is `https://openrae.github.io/changeling/`. A GitHub Actions workflow publishes it from `main`.
- The architecture model permits the `breaking` change kind for the `cli`, `cli_persistent`, `configuration`, and `schema` contracts.
  Each design must declare the kind of its contract change.
- The architecture model has a trust boundary for the publication of the documentation site.

## Consequences

- A user must change the command, the configuration file name, the environment variables, and the directives at the upgrade.
- The old module path gives only the releases before the rename.
- An upstream change needs the path and name changes that [ADR 0003](0003-upstream-changes.md) describes.
