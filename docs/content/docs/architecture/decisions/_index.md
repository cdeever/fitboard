---
title: "Decisions"
weight: 90
bookCollapseSection: true
---

# Architecture Decision Records

The design forks: where more than one option was viable, what was chosen,
why, and what was accepted in choosing it. Read this index before reopening a
question. If a record answers it, the answer stands until a new record
extends or supersedes the old one; an accepted record is not rewritten.

A record is `Proposed` until the owner accepts it.

| Record | Status | Date | In short |
|---|---|---|---|
| [ADR-0004](0004-the-display-starts-from-the-cover-screen.md) | Accepted | 2026-12-31 | the display's firmware starts as a copy of EdS's cover screen |
| [ADR-0003](0003-one-retained-message-per-screen.md) | Accepted | 2026-12-31 | each screen is one retained MQTT message, named for the screen |
| [ADR-0002](0002-activities-are-kept-in-sqlite.md) | Accepted | 2026-12-31 | activities are kept in SQLite, as a copy of Garmin's that can be thrown away |
| [ADR-0001](0001-the-backend-is-one-go-program.md) | Accepted | 2026-12-31 | the backend is one Go program, which calls Garmin's API itself |
