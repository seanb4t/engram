# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words.

## Questions

### Q1: A Claude Code user who has the engram plugin would see each skill twice, once from the plugin and once from the server. Who owns the five skills?

**Answer:** Server, flag default on. The server serves the skills behind `ENGRAM_MCP_SKILLS`
(default `true`). The plugin stops shipping skills and keeps only the hooks and `/engram-setup`.
