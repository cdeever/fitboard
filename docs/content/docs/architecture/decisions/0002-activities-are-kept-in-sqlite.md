---
title: "ADR-0002: Activities Are Kept in SQLite"
weight: 2
---

# ADR-0002: Activities Are Kept in SQLite, as a Copy of Garmin's That Can Be Thrown Away

| | |
|---|---|
| **Status** | Accepted 2026-12-31 |
| **Date** | 2026-12-31 |
| **Scope** | Where the backend keeps the activities it reads, and what happens when they are lost. Not how often Garmin is asked. |

---

## Context

The six numbers need every activity of the year, and further back for the
streak and for "days since last run". The backend is the only thing that
writes them and the only thing that reads them.

There is little to keep. The owner's whole history is about 3,000
activities over twenty years, read from Garmin in 31 requests and 21 seconds
on 2026-12-31.

Garmin stays the truth. An activity can be corrected, given another type or
deleted there after it was first read. And a Deevnet IoTaaS workload has no
backup: a replaced one starts empty.

## Options considered

**SQLite.** One file beside the program, with nothing else to run. It allows
one writer at a time, and there is one.

**MySQL**, the first idea. A server to run, secure and upgrade, with a
password to look after, for a few thousand rows with one user. Better if
several programs on several machines needed the same data.

**No store: everything in memory, read from Garmin at each start.** The
least to build, and the history is short enough to allow it. But a restart
while Garmin cannot be reached would leave nothing to show, and v1 promises
that the display keeps its numbers when Garmin is cut off.

## Decision

**Activities are kept in SQLite, through `modernc.org/sqlite`, with no cgo,
and the file may be deleted at any time.**

- Only what the numbers need is kept: Garmin's identifier, the type, the
  start time (local and UTC), the distance and the duration. No location, no
  heart rate.
- An empty store is filled from Garmin's whole history without being asked.
- **A full read replaces what is there**, in one transaction, so that an
  activity corrected or deleted in Garmin Connect is corrected or deleted
  here. How often that is done, between the frequent reads of recent
  activities, is left to the build.
- Everything that touches the database is in one package. Nothing else
  writes SQL.

## Consequences

- **No backup is needed.** Losing the file costs a full read.
- **A schema change needs no migration.** The file is dropped and filled
  again.
- **If Garmin's API closes, the store is the only copy the backend has**, and
  this record would have to change. The owner's data is still in Garmin
  Connect, which can export it.
- **Moving to a database server later changes one package**, if something
  else ever needs to read the activities.

## What would settle it

v1's own test: the store wiped on the workload, and seen to fill itself
again with the same six numbers.

**Accepted, 2026-12-31**, by the owner.

**Tested on the workload the same day.** The store was wiped, and filled
itself again in 30 seconds with the same six numbers.
