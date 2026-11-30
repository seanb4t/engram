# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words.

## Questions

### Q1: go-sdk has no Events support. Should the change plan to wait for go-sdk, or build on the go-sdk custom-method API now?

**Answer:** Propose the change now and gate the implementation on go-sdk Events support. The
requester also asked why Events is not in a go-sdk release yet. The researched reason: the only
go-sdk issue, modelcontextprotocol/go-sdk#1325, is labeled P3 and has no maintainer reply, and it
asks for the older top-level `events` capability key, not the Final `extensions` key. Design D1
records the earlier path as the requester's later choice.
