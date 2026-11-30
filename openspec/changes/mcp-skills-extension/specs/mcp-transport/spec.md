# Spec Delta

## ADDED Requirements

### Requirement: The resources capability grants no notifications

The skills surface can add a `resources` capability to the `initialize` and `server/discover`
results. That capability SHALL carry `listChanged` false and no `subscribe`, because the embedded
skill files never change while the server runs. A 2026-07-28 `subscriptions/listen` call for
resource-list changes SHALL complete at once, grant no subscription and hold no connection open.

#### Scenario: The resources capability carries no notification flags

- **WHEN** `ENGRAM_MCP_SKILLS` is `true` and a 2026-07-28 client calls `server/discover`
- **THEN** `capabilities.resources` carries neither `listChanged: true` nor `subscribe: true`

#### Scenario: A resource-list listen call completes at once

- **WHEN** `ENGRAM_MCP_SKILLS` is `true` and a 2026-07-28 client POSTs `subscriptions/listen` that asks for resource-list changes
- **THEN** the response completes without waiting, and grants no resource-list subscription
