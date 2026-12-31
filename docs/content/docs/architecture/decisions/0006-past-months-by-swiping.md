---
title: "ADR-0006: Past Months by Swiping"
weight: 6
---

# ADR-0006: Past Months Are Summaries, Sent Together and Reached by Swiping

| | |
|---|---|
| **Status** | Accepted 2026-12-31 |
| **Date** | 2026-12-31 |
| **Scope** | What the display shows of past months, how it gets them, and what a swipe does. It extends [ADR-0003](0003-one-retained-message-per-screen.md) with a second message, and [ADR-0005](0005-the-display-sleeps-until-touched.md) with a use for a touch on a lit screen. Not the other sports' screens, nor how one will move between them. |

---

## Context

The running screen shows how the owner stands now. On January 1 its month and
year go to zero, and last year is out of reach. The backend has twenty years
of activities, and the display has a touch panel.

## Options considered

**What a past month shows.** The same six numbers as they stood on its last
day; only the month's miles, on today's screen; or a summary of the month.
The first puts "today" and "days since" of some long gone day on the screen.
The second says little.

**How the display gets them.** It could ask for a month and be answered, but
then a swipe needs the backend, and shows nothing when it is away. Or every
month is sent beforehand and kept. Twenty-four are about two kilobytes.

## Decision

**A past month is a summary: its miles, its runs, the longest of them, its
active days, and the year's miles up to its end.** The owner chose it, and
twenty-four months of them.

They are one retained message on `fitboard/display/running-months`, newest
first, beginning with the month before this one:

```json
{"months": [
  {"month": "2026-12", "miles": 42.7, "runs": 9, "longest": 8.1, "active": 17, "year": 296.31},
  {"month": "2026-11", "miles": 38.02, "runs": 8, "longest": 6.2, "active": 15, "year": 253.61}
]}
```

- **It is sent whenever the running message is**, and changed by ADR-0003's
  rules. `active` is days with an activity of any sport, as the streak's are.
  A run counted here is a run counted there, a triathlon's leg included.
- **A swipe to the left goes back a month, and one to the right comes
  forward**, ending at the running screen.
- **The running screen comes back by itself** when the display sleeps, and
  when there is a new run.
- **The touch that wakes the display does only that.** The finger lifts
  before a swipe counts.
- **"As of" is month/day and a 24-hour clock**, on every screen.

## Consequences

- **Swiping needs nothing but the display**, and works with the broker away.
- **Sideways is now taken.** When v2 brings more sports, moving between them
  needs a way of its own, such as up and down.
- **A correction in Garmin Connect to an old month shows within a day**, with
  the backend's daily whole read.

## What would settle it

The owner accepting it, and a month on the display agreeing with
`fitboardd -show -on` its last day.
