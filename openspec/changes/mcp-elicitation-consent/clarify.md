# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words.

## Questions

### Q1: Which tools should ask the user for consent?

**Answer:** "archive_memory / restore_memory, delete_all, delete_memory". `supersede_memory` was
offered and not chosen.

### Q2: When a client does not declare the elicitation capability, what should a consent-gated tool do?

**Answer:** "Keep today's behavior (Recommended)": run as today and rely on the skill's consent
rule. Elicitation adds a server-side gate only where the client supports it.
