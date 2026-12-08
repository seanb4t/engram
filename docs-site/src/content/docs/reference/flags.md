---
title: Feature Flags
description: Every feature flag that engram declares, with its type, variants, default, owning issue and removal condition.
---

This page lists every feature flag that engram declares in code. A flag guards the rollout of a new behavior, and you remove it when its removal condition holds. The [configure guide](/guides/configure/#feature-flags) explains how to target a flag, and the [feature flags](/contributing/feature-flags/) contributing page explains what a flag can gate.

If you configure nothing, each flag resolves to its default variant. The variants column shows each variant as `name=value`. A test in `internal/flags` compares this table with the declarations in `internal/flags/registry.go`, so the two always agree.

| Key | Type | Variants | Default | Issue | Remove when |
|-----|------|----------|---------|-------|-------------|
| `worker.due` | bool | off=false, on=true | `off` | #1078 | The chart turns the due job on by default for one release with no incident |
| `worker.revalidate` | bool | off=false, on=true | `off` | #1094 | The chart turns the revalidation job on by default for one release with no incident |
