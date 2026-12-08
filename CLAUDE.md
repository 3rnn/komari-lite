@AGENTS.md

## Claude Code

Subagents in `.claude/agents/` split the reduction work by trust layer:

- `slop-gardener`: removes one feature, dead path, or stale copy per change, end to end.
- `guardrail-smith`: turns a repeated correction into a deterministic check and ratchets its baseline.
- `runtime-verifier`: drives the running app through `docs/feature-map.md` and returns evidence.
- `slop-reviewer`: reviews a diff against `AGENTS.md` before it is proposed. Read-only.

For a reduction task, use them in this order: gardener → reviewer → verifier.
Bring in `guardrail-smith` whenever the reviewer reports the same problem twice.
