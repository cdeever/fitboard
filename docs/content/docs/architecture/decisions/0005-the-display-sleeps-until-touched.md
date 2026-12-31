---
title: "ADR-0005: The Display Sleeps until Touched"
weight: 5
---

# ADR-0005: The Display Sleeps after Five Minutes, and a Touch Wakes It

| | |
|---|---|
| **Status** | Accepted 2026-12-31 |
| **Date** | 2026-12-31 |
| **Scope** | When the display is dark and what lights it. It adds touch and sleep, which [ADR-0004](0004-the-display-starts-from-the-cover-screen.md) left out of v1. Not what a touch might do on a lit screen later. |

---

## Context

The proposal wanted a display that is always in view. The first one is, and
it is also a light that is on all night. The board has a touch panel that
nothing uses, and EdS's cover screen has shown that touch and sleep work on
it.

## Options considered

**Dark at night only.** Keeps the reminder in view all day. It needs hours to
be set, and the time to be known.

**Dark after a few minutes without a touch.** Simple, and the same at any
hour. But the numbers are then seen only by someone who asks, which is what
the proposal set out to avoid.

**Both**, with a longer wait in the day.

## Decision

**The owner chose: the display goes dark five minutes after it was last given
a reason to be lit.** Its light goes off and its panel sleeps.

- **A touch lights it**, anywhere on the screen. On a lit screen a touch
  starts the five minutes again, and does nothing else.
- **A new run lights it**, so that the moment the numbers change is still
  seen without asking. A run is new when the message has fewer days since the
  last one, or more miles for the same year. Midnight's message is not one.
- **A lost connection lights it, and keeps it lit**, with its corner marked.
  Dark means asleep, never broken. It has to be lost for a minute first, so
  that a moment without WiFi does not light a bedroom.
- **Until it has numbers it stays lit.** One just plugged in shows that it
  works.
- **Asleep is not off.** WiFi and the broker stay up. What arrives is kept,
  and drawn before the light comes on.

## Consequences

- **"Days since last run" no longer goes up in plain view.** If that turns
  out to matter, dark at night only is the option to come back to.
- **Numbers that turn old do not light it.** The amber shows at the next
  touch.
- **The rule is pure C**, tested on a computer.

## What would settle it

The owner accepting it, and each of the three seen to light the display.
