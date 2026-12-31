---
title: "ADR-0001: The Backend Is One Go Program"
weight: 1
---

# ADR-0001: The Backend Is One Go Program, Which Calls Garmin's API Itself

| | |
|---|---|
| **Status** | Accepted 2026-12-31 |
| **Date** | 2026-12-31 |
| **Scope** | The language of fitboard's backend, and how it reaches Garmin. Not where activities are kept ([ADR-0002](0002-activities-are-kept-in-sqlite.md)), nor the message sent to the display, nor the display's firmware. |

---

## Context

The backend reads activities from Garmin on a schedule, works out six
numbers, and publishes them on the MQTT broker. It runs unattended on a
Deevnet IoTaaS workload.

What it needs from Garmin is small. A key is exchanged for a token that
lasts 24 hours, and one request returns a page of activities. This was
tried against the owner's account on 2026-12-31.

Garmin publishes a client for the Personal API, in Python
([connect-personal-api-python](https://github.com/garmin/connect-personal-api-python)).
There is none from Garmin in Go that we know of.

## Options considered

**Go.** One static binary with nothing else to install. It is what most of
EdS's services, the music inventory and the NTP appliance are written in, so
the broker connection, tests and deployment have examples to follow.
Garmin's client cannot be used, so its two calls are written here.

**Python, with Garmin's client.** Garmin maintains the calls, and may follow
its own changes sooner. The deployment carries an interpreter and packages,
and the client brings far more than the two calls needed. EdS uses Python
where the work leans on its libraries; adding up miles does not.

## Decision

**The backend is one Go program, and it calls Garmin's API itself.**

- Everything that speaks to Garmin is in one package. Nothing else knows
  Garmin's addresses, field names or activity labels.
- The sums are in a package of their own. It is given activities, a date and
  a time zone, and touches neither the network nor the clock, so that Sunday
  weeks and midnight can be tested on any day.
- Garmin's Python client is read as the reference for how the API behaves,
  and is not a dependency.

## Consequences

- **A change in Garmin's API is ours to follow.** Garmin says the available
  attributes may change. Keeping its calls in one package keeps the repair
  small.
- **Tests never call Garmin.** They use made-up answers in Garmin's shape,
  since the repository is public and the owner's activities stay out of it.
- **Python stays open** for a later service that needs its libraries. This
  record is about the backend only.

## What would settle it

The owner accepting it. The calls themselves are already known to work.

**Accepted, 2026-12-31.** Building the reader the same day found a third call
to be needed: Garmin lists a triathlon as one `multi_sport` activity, and
only its detail names the legs, which are read one by one.
