# Spec Delta

## ADDED Requirements

### Requirement: list_rules states where rules are enforced

The `list_rules` MCP tool description SHALL end with one sentence that the client capability
registry renders. The sentence SHALL name each client whose `rule-judge` level is `supported`, or
SHALL state that no client enforces rules at tool time. The tools reference page and the Rules
section of the `curating-memory` skill SHALL carry the same sentence in an anchored region.

#### Scenario: No client enforces rules

- **WHEN** no client declares `rule-judge` as `supported` and a client lists the MCP tools
- **THEN** the `list_rules` description says that no client enforces rules at tool time and that the agent must follow them itself

#### Scenario: Description and reference agree

- **WHEN** a contributor runs `task surfaces:gen`
- **THEN** the sentence in `reference/tools.md` and in the `curating-memory` skill equals the sentence in the `list_rules` description byte for byte

#### Scenario: Input schema unchanged

- **WHEN** a client lists the MCP tools after this change
- **THEN** the `list_rules` input schema is the same as before this change
