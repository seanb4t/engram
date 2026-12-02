---
title: Feature Flags
description: What a feature flag can gate in engram, what it never gates, and the rules that every flag follows.
---

A feature flag guards the rollout of a new behavior. It gives the behavior a kill switch at run time, and it can name a variant for an experiment. engram evaluates flags through OpenFeature in `internal/flags`. The [flags reference](/reference/flags/) lists every declared flag, and the [configure guide](/guides/configure/#feature-flags) explains how an operator targets one.

## Where each concern belongs

A flag is one of five homes for a choice. Put each concern in its home.

| Concern | Belongs in |
|---|---|
| Who can do what | Authorization policy |
| Wiring and limits | The configuration registry in `internal/config` |
| The policy of a user, such as how strictly a rule is enforced | Data in engram |
| Rollout, kill switch, experiment | A feature flag |
| Design invariants: no auto-extraction, consent, a worker job never changes content | Code. Never a flag |

## The three invariants

Three design choices are never a flag, and no configuration can turn them off:

1. engram never extracts a memory on its own. Every record comes from an explicit call.
2. A destructive tool asks for the consent of the user. A flag never skips that step.
3. A worker job never changes the content of a record.

## The rules for a flag

- Each flag names the issue that owns it and the condition that removes it. If that condition holds, remove the flag and its declaration.
- The default variant is the safe one: the behavior before the flag existed, or off for a new behavior.
- Each flag has a declaration in `internal/flags/registry.go` and a row on the flags reference. Configuration cannot add a flag that the code does not declare, so a typo or an invariant key in `ENGRAM_FLAGS` stops the start.

The code enforces the declaration rules. The plan review of each change that declares a flag checks the flag against the table above.
