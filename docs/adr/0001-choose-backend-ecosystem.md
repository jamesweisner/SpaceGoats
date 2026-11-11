# ADR-0001: Choose Backend Ecosystem

## Decision

* Language: Go
* Package management: Go Modules
* WebSocket library: [github.com/coder/websocket](http://github.com/coder/websocket)

## Rationale

* Simple, readable language that is easy to understand and maintain.
* Excellent concurrency support through goroutines and channels.
* Well suited to long-running, I/O-heavy WebSocket servers.
* Compiles to a standalone binary for straightforward Linux deployment.
* Encourages explicit code and relatively simple architecture.
* Strong fit for a small, single-server game backend.

## Alternatives Considered

* TypeScript: Excellent web ecosystem and broad tooling support. However, its larger ecosystem and flexibility offer more opportunities for unnecessary dependencies and architectural complexity.
* Rust: Excellent performance and memory safety, but greater implementation complexity and a steeper learning curve than this project requires.
