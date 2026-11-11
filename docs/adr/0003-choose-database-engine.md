# ADR-0003: Choose Database Engine

## Decision

- Database: SQLite
- Journal mode: WAL
- Go driver: [modernc.org/sqlite](http://modernc.org/sqlite)

## Rationale

- Lightweight, embedded database with no separate database server to manage.
- Well suited to deployment on a single Linux server.
- Handles the project's relatively small persistent dataset.
- WAL mode allows concurrent readers while writes are occurring.
- Pure Go driver avoids CGO and external C dependencies.
- Minimal operational overhead.

## Alternatives Considered

- PostgreSQL: More capable of handling concurrent writes and larger workloads, but introduces additional operational complexity.
