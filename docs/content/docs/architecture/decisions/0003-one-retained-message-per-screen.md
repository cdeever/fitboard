---
title: "ADR-0003: One Retained Message per Screen"
weight: 3
---

# ADR-0003: Each Screen Is One Retained MQTT Message, Named for the Screen

| | |
|---|---|
| **Status** | Accepted 2026-12-31 |
| **Date** | 2026-12-31 |
| **Scope** | The topic and the message between the backend and the display, when it is sent, and who may send and read it. Not how the display draws it, nor what the biking, swimming and gym screens will hold. |

---

## Context

The backend does all the sums and the display only draws them. What passes
between them is the one thing both programs depend on, and the board that
reads it will be replaced before long.

The display can start at any time and must have its numbers at once. It must
also say when they are old: Garmin, the backend or the broker may be out of
reach for hours.

The broker confines the tenant to topics under `fitboard/`, and gives each
account patterns it may publish and subscribe to. Its documentation does not
say whether a retained message outlives a restart of the broker.

## Options considered

**A topic per screen, one JSON message in it.** The numbers on a screen
always belong together. A new board, or a second display, reads the same
topic with no change to the backend.

**A topic per device**, as the starter tenant has it
(`sensors/display-1/command`). Then the backend must know which displays
exist, and send each its own copy.

**A topic per number.** Nothing to parse. But six messages can arrive with
midnight between them, and the screen would mix two days.

## Decision

**The running screen is one retained message on `fitboard/display/running`,
sent at QoS 1.** A later screen gets a topic of its own beside it.

```json
{
  "date": "2027-01-09",
  "miles": {"day": 3.11, "week": 12.4, "month": 21.75, "year": 21.75},
  "days_since": 0,
  "streak": 5,
  "read": "2027-01-09T08:45:12-05:00"
}
```

| Field | |
|---|---|
| `date` | the day the numbers are for, in the owner's time zone |
| `miles` | since the start of the day, the week (Sunday), the month and the year; rounded to hundredths |
| `days_since` | days since the last run, 0 on the day of one; `null` if there has never been one |
| `streak` | days in a row with any activity |
| `read` | when Garmin last answered, with the owner's offset from UTC |

- **It is sent after every read that succeeds, at the owner's midnight, and
  on every connection to the broker.** The last puts it back if the broker
  has lost it.
- **Nothing is sent until Garmin has been read once.** Zeros would look like
  numbers.
- **`read` is how the display knows its numbers are old.** When Garmin cannot
  be reached, midnight still sends a message, with the old `read` in it.
- **A field may be added at any time**, and a display ignores one it does not
  know. Renaming, removing or changing the meaning of one takes a new topic.
- **The backend may publish to `display/+` and subscribe to nothing. The
  display may subscribe to `display/+`, and publish only its own log.**

## Consequences

- **A new board needs no change here**, only an account that may read
  `display/+`.
- **The display needs the time** to judge the age of `read`. Without it, it
  can still show when the numbers are from.
- **A display cannot tell a stopped backend from a quiet one** until `read`
  is older than a few polls. That is soon enough for numbers that change once
  a day.
- **The message can be read by anything in the tenant** that is given
  `display/+`. It holds totals and dates, and no place or heart rate.

## What would settle it

The owner accepting it, and the display's own account reading the message
from the broker after it was sent.
