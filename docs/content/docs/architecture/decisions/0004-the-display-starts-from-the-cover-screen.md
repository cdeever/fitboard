---
title: "ADR-0004: The Display Starts from the Cover Screen"
weight: 4
---

# ADR-0004: The Display's Firmware Starts as a Copy of EdS's Cover Screen

| | |
|---|---|
| **Status** | Accepted 2026-12-31 |
| **Date** | 2026-12-31 |
| **Scope** | What the display's firmware is written in and starts from, what is left out of v1, and how it tells that its numbers are old. Not the message it reads ([ADR-0003](0003-one-retained-message-per-screen.md)), nor which board comes next. |

---

## Context

The first display is an ESP32-2432S028R, a 2.8-inch, 320 x 240 board. EdS's
[cover screen](https://github.com/cdeever/eds/tree/main/firmware/cover-screen)
has run on the same board since October 2026. It is C on ESP-IDF 6.1, and
already has the panel, WiFi, the broker over TLS, and credentials that are
provisioned from the tenant and never compiled in.

What fitboard draws is different. The cover screen shows a picture and takes
touches; this one shows text and takes none. The board will be replaced
before long.

## Options considered

**A copy of the cover screen, cut down.** The parts that are hard to get
right on this board are done and proven. A fix found in one is owed to the
other by hand.

**A component both repositories share.** No fix is owed twice. But it ties
two projects' releases together for a few hundred lines, and fitboard was
kept apart from EdS on purpose.

**MicroPython**, as the tenant's starter has it. Quicker to change, but the
panel, smooth text and unattended recovery would all be new work.

## Decision

**The display's firmware is C on ESP-IDF, in `firmware/display`, and starts
as a copy of the cover screen's.**

- **Copied:** the panel, WiFi, the broker connection, the event log, the
  credentials and their provisioning, and the two-slot flash layout.
- **Left out of v1:** touch, sleep, and updates through the broker. The two
  slots stay, so that updates can come later without a new layout.
- **No presence topic.** ADR-0003 lets the display publish only its log.
- **What is drawn is pure C**, with nothing from ESP-IDF. It is given the
  message, the state of the connection and the time, and fills a band of
  pixels. It is tested on a computer, which also saves pictures of it, and a
  new board needs only a new panel driver and, if its size differs, a layout.
- **The text is Barlow Semi Condensed**, under the SIL Open Font License,
  turned into bitmaps by a tool kept beside it.

**The numbers are old when Garmin was last read over an hour ago, or when
their day has ended.** The time they are from is always shown, and turns
amber when they are old. A display that does not know the time judges by the
message alone: old then means last read over an hour before the day it is for
began.

## Consequences

- **A fix to a copied part is owed to EdS, and one there to this.**
- **Without a time server the display is slow to notice.** It still says when
  its numbers are from. Whether the IoT WiFi reaches one is found out on the
  board.
- **Another font size means running the tool again**, and each costs flash.

## What would settle it

The owner accepting it, and the display running for a day on the desk.
