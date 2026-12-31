---
title: "ADR-0007: Biking Is Below Running"
weight: 7
---

# ADR-0007: Biking Has the Running Screen's Shape, and Is Pulled Up from below It

| | |
|---|---|
| **Status** | Accepted 2026-12-31 |
| **Date** | 2026-12-31 |
| **Scope** | The biking screen: what counts as a ride, what is shown, its messages, and how one moves between sports. It extends [ADR-0003](0003-one-retained-message-per-screen.md) and [ADR-0006](0006-past-months-by-swiping.md), and supersedes which way ADR-0006 swipes. Not swimming or the gym. |

---

## Context

The proposal has a biking screen in v2, and a display that moves through the
sports by itself. Since then the display has learned to be touched, and to
sleep, and sideways moves through the months.

## Options considered

**Moving by itself**, as the proposal had it. Nobody needs to touch it. But a
display that is dark after five minutes has little time to show two sports,
and one that moves on while it is being read is a nuisance.

**Moving by a swipe**, up and down.

**Showing road, mountain and stationary rides apart.** The owner's watch
labels nearly all of theirs plain `cycling`, so there is nothing to tell them
apart by.

## Decision

**The owner chose: biking is below running, and a swipe up pulls it into view.
A swipe down goes back. Left and right move through the months in both.**

- **The biking screen is the running screen's**, with rides in place of runs:
  the four distances, days since the last ride, and the same active-day
  streak, which is of any sport. It has a colour of its own.
- **Every kind of cycling Garmin names is a ride**, indoors and electric
  included. A stationary ride with no distance adds no miles, and is still a
  ride: it counts in the month and sets "days since" to zero.
- **A swipe to the right goes back a month, and one to the left comes
  forward**, the reverse of ADR-0006. The finger pulls the screen along, as
  it does up and down, and the past is to the left, as on a calendar.
- **The month stays when the sport changes**, so that November's rides are one
  swipe from November's runs.
- **Running is what the display goes back to** when it sleeps.
- **A new ride lights the display, and shows biking**, as a new run lights it
  and shows running.
- **Its messages are `fitboard/display/biking` and
  `fitboard/display/biking-months`**, in the form of running's, with `rides`
  where running's months have `runs`. All four are sent together.

## Consequences

- **Biking is seen only by someone who swipes to it**, or just after a ride.
- **A third sport goes below biking.** Swimming would need its distances in
  something other than miles.

## What would settle it

The owner accepting it, and the biking screen agreeing with `make status`.
