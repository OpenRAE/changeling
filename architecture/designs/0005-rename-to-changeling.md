---
design: 5
issue: 313
title: The rename to Changeling
---

# Design 0005: The rename to Changeling

## Problem

Issue 313 renames the fork to Changeling. The model holds the module path and the path of each package.

## Design

The module path becomes `github.com/OpenRAE/changeling`. Each package path in the model changes with it.
The binary entry point moves from `cmd/gremlins` to `cmd/changeling`.
The identifiers of the system and the CLI container change to the new name.

The layers, the components, and their permitted dependencies do not change.
[ADR 0016](../../docs/adr/0016-rename-to-changeling.md) records the decision.
