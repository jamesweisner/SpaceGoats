# ADR-0005: Testing Approach

## Decision

* Server: Go's standard `testing` package, run with `go vet` and `go test`.
* Client: the TypeScript type-check (`vue-tsc`, run by `npm run build`) is the only automated check. No client test framework for now.

## Rationale

* The game rules live on the server, so that's where tests are most valuable.
* The standard library covers server testing without adding dependencies.
* The client is mostly presentation. Type-checking catches the common mistakes, such as protocol fields drifting out of sync with the server, without extra tooling.
* A client test framework can be added once the client has logic that's worth testing on its own.

## Alternatives Considered

* Vitest for client unit tests: integrates well with Vite, but there's little client logic to test yet, so it would be a speculative dependency.
* Browser end-to-end tests (Playwright): exercises the full stack, but it's slow and brittle, and it's heavy infrastructure for a prototype.
* Go assertion libraries (testify): shorter assertions, but it's an extra dependency the standard library makes unnecessary.
