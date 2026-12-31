---
title: "A Fitness Display"
weight: 1
---

# Proposal: A Fitness Display

| | |
|---|---|
| **Status** | v1 built and running since 2026-12-31; its choices are in the [decisions](../decisions/_index.md). v2 and later are still proposals |
| **Date** | 2026-12-31 |
| **Where** | A new monorepo, `cdeever/fitboard`: a backend service on a workload of its own Deevnet IoTaaS tenant, and a display on the site's IoT Wi-Fi |
| **Would extend** | Nothing yet; this is the first page. It borrows from EdS's [cover screen](https://github.com/cdeever/eds/tree/main/firmware/cover-screen) and follows Deevnet IoTaaS's rules for tenants and their devices |

Fitboard is a small stand-alone Wi-Fi display that shows how much its owner
has exercised, and how long it has been since they last did. A backend
service reads the owner's activities from Garmin, does the sums, and sends
the finished numbers to the display. Its one customer is the owner, who wants
to stay motivated through 2027.

## Why

The numbers already exist, in Garmin Connect, but only for someone who opens
an app to look. The days when a reminder would help most are the days nobody
opens it. A display that is always in view shows the miles adding up, and
shows "days since last run" going up when they are not.

Now, because the year is about to start: every year-to-date number begins at
zero on January 1.

## What it is

- **The display shows one sport at a time.** Running comes first. Biking,
  swimming and the gym each get a screen later, and the display then moves
  through them by itself.
- **The running screen has six numbers.** Miles for the day, the week, the
  month and the year to date; days since the last run; and the active-day
  streak.
- **Every run counts.** Outdoor, trail and treadmill runs all add miles, and
  any of them sets "days since last run" back to zero.
- **Periods are the calendar's, in the owner's local time.** The week starts
  on Sunday.
- **The streak is days in a row with any activity, of any sport.** So the
  backend reads every activity from the first version, though only running
  has a screen. A day that is not over does not break the streak: until
  something is recorded today, it stands at yesterday's count.
- **The backend does all the sums.** The display is sent finished numbers and
  only draws them. The board will be replaced before long, and a new one
  should need new drawing code and nothing else.
- **The numbers change at midnight without a new activity.** "Days since" and
  the day's miles depend on the date, so the backend sends them again when
  the day turns.
- **Data comes through Garmin's Personal API.** It is Garmin's official way
  for people to read their own data. The owner makes a key in Garmin Connect;
  it lasts at most a year, and each access token lasts 24 hours
  ([Garmin's FAQ](https://developer.garmin.com/gc-developer-program/personal/personal-faq/)).
  It is pull only, so the backend asks on a schedule.
- **Old numbers look old.** When Garmin or the broker cannot be reached, the
  display keeps the last numbers and says when they are from.

## What it is not

- **Not a replacement for Garmin Connect.** Garmin stays the truth for every
  activity. Nothing is entered or corrected here.
- **Not a coach.** It gives no training advice, and no health data such as
  sleep or heart rate is read.
- **Not for more than one person.** Garmin's Personal API is for an
  individual's own data, for non-commercial use.
- **Not built on an unofficial Garmin login.** The community libraries that
  sign in as the owner stopped working for many users in March 2026, and
  they need the account's password.
- **Not a client of Garmin on the display.** The Garmin key stays in the
  backend; the display holds only its Wi-Fi and broker credentials.
- **Not part of EdS.** It starts on the same kind of board and may copy code,
  but it has its own repository, tenant and credentials.

## The MVP

The smallest thing that is useful end to end: the owner goes for a run, the
watch syncs, and the running screen changes without anyone touching it.

- One backend service: it reads activities from Garmin on a schedule, keeps
  them, works out the six numbers, and publishes them as one retained MQTT
  message.
- One display: an ESP32-2432S028R, the 2.8-inch, 320 x 240 board EdS's cover
  screen uses, showing the running screen only.
- One tenant on Deevnet IoTaaS: the workload, the broker accounts and the
  display's Wi-Fi key.

On the first day, the owner puts it on the desk, reads "days since last run",
and goes for a run to set it to zero.

## Versions

- **v1, the MVP:** the running screen on the EdS board, with miles for the
  day, week, month and year, days since the last run, and the active-day
  streak.
- **v2:** a biking screen (road, mountain and stationary) and a swimming
  screen (pool and open water), and the carousel that moves through them.
- **Later:** the gym screen, once it is known what it should show; a new
  display board; goals and pace against them; this year compared with last
  year; streaks of weeks.

## Open questions

- **What Garmin calls each activity.** Its public pages do not say whether
  the Personal API separates road, mountain and stationary rides, or pool and
  open-water swims. Found out by making a key and reading the owner's own
  activities. v2 depends on it; v1 needs only to tell a run from the rest.
- **How far back Garmin answers.** Not stated. It decides whether the streak
  and "days since" are right on the first day, or whether activities from
  2026 are imported from an export.
- **How often to ask.** Garmin limits requests and does not publish the
  numbers. It decides how soon after a sync the display changes.
- **Where activities are kept.** The owner suggested MySQL. The
  recommendation is SQLite, a file beside the service: there is one writer
  and a few hundred activities a year, and nothing else to run or back up.
  Needs an ADR.
- **What the backend is written in**, and whether the display's firmware
  starts as a copy of the cover screen's. Needs an ADR each if there is a
  real choice.
- **How a Garmin key that is about to expire is noticed.** Garmin sends an
  email about a week before. Whether the display should also say so is the
  owner's to decide.
- **Which board comes next.** The owner will pick it. If that happens before
  v2 is cut, the new board may belong in v2, so that its screens are laid out
  only once.
- **The tenant's name.** `fitboard` is assumed; the Deevnet operator admits it.
