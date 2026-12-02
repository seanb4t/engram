# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words. The scope, the table of what a
flag is, and what is out of scope come from #1108.

## Questions

### Q1: Which default provider does engram use, and how does a flag value change?

**Answer:** The SDK in-memory provider, filled from one new configuration key, `ENGRAM_FLAGS`. The
key loads env-first through `internal/config`, and the Helm chart renders it from a map. A change
of the key needs a restart. Rejected: a watched flag file, because it is the first configuration
file in engram. Also rejected: the flagd provider in file mode as the default, because a file is
then mandatory and the module is large. The owner answered in this session on 2026-12-01.

### Q2: Does this change ship a remote provider for a flag service?

**Answer:** Yes. `ENGRAM_FLAGS_PROVIDER=ofrep` uses the OFREP provider of `go-sdk-contrib`. A
flag service that speaks OFREP then changes a flag at run time. The owner answered in this
session on 2026-12-01.

### Q3: Which targeting does the configuration provider support?

**Answer:** Rules that match owner, client and scope lists, where the first matching rule wins.
A rule can also split callers by a stable percentage that a hash of the owner decides. The split
serves an experiment such as the one that #725 asks for. The owner answered in this session on
2026-12-01.
