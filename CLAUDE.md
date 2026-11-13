# Project Guidance

## Big Picture Goals

This project is primarily for my professional portfolio to demonstrate capability with agentic coding. As such:

- Prefer simple, understandable solutions over unnecessary abstractions.
- Minimize dependencies and infrastructure complexity.
- Avoid speculative features and premature optimization.

## Specifications

Please see `docs/index.md` for project specifications.

## Checking changes

- Server: `cd server && go vet . && go test .`
- Client: `cd client && npm run build` (type-checks and builds)

## Docs

Describe rules and behavior in the docs, not tunable values. Point to where a value lives in code (e.g. "build times per level are in `buildTimes` in `server/world.go`") instead of copying it, so tuning doesn't require doc edits.

## Architecture Decision Records (ADRs)

Keep implementations consistent with the established architecture decision.
Ask before making significant architectural changes or introducing additional complexity.
Architecture decisions are documented in `docs/adr/` using the filename format:

`####-description-here.md`

### Working with ADRs

1. Read all relevant ADRs before making significant architectural or technology choices.
2. Treat accepted ADRs as authoritative project decisions.
3. Follow existing decisions unless there is a concrete reason they no longer make sense.
4. Do not introduce dependencies or major infrastructure that conflict with existing ADRs without discussing it first.
5. If a proposed change would supersede an existing decision, explain why and propose a new ADR before implementing.
6. Do not silently modify existing ADRs to reflect new decisions.

### Writing ADRs

Use the following format:

```markdown
# ADR-####: Title

## Decision

Describe the chosen approach.

## Rationale

Explain why this approach was selected.

## Alternatives Considered

List the meaningful alternatives and briefly explain why they were not selected.
```

Keep ADRs concise and focused. Avoid unnecessary metadata, lengthy explanations, and documenting implementation details that belong elsewhere.

## Source control

Let me worry about pushing and branching. Just make code changes on the current branch and commit only when instructed.

Line endings are normalized to LF by `.gitattributes`. Don't check, convert, or comment on CRLF/LF.
