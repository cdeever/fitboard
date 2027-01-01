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
| [ADR-0008](0008-a-tile-for-each-activity.md) | Accepted | 2027-01-01 | the larger display shows a tile for each activity, and the backend says which |
| [ADR-0007](0007-biking-below-running.md) | Accepted | 2026-12-31 | biking has the running screen's shape, and is pulled up from below it; a swipe to the right goes back a month |
| [ADR-0006](0006-past-months-by-swiping.md) | Accepted | 2026-12-31 | a swipe shows a past month's summary; twenty-four are sent together |
| [ADR-0005](0005-the-display-sleeps-until-touched.md) | Accepted | 2026-12-31 | the display goes dark after five minutes; a touch, a new run or a lost connection lights it |
| [ADR-0004](0004-the-display-starts-from-the-cover-screen.md) | Accepted | 2026-12-31 | the display's firmware starts as a copy of EdS's cover screen |
| [ADR-0003](0003-one-retained-message-per-screen.md) | Accepted | 2026-12-31 | each screen is one retained MQTT message, named for the screen |
| [ADR-0002](0002-activities-are-kept-in-sqlite.md) | Accepted | 2026-12-31 | activities are kept in SQLite, as a copy of Garmin's that can be thrown away |
| [ADR-0001](0001-the-backend-is-one-go-program.md) | Accepted | 2026-12-31 | the backend is one Go program, which calls Garmin's API itself |
