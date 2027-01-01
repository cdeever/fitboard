---
title: "ADR-0008: A Tile for Each Activity"
weight: 8
---

# ADR-0008: The Larger Display Shows a Tile for Each Activity, and the Backend Says Which

| | |
|---|---|
| **Status** | Accepted 2027-01-01 |
| **Date** | 2027-01-01 |
| **Scope** | Which activities are shown, what counts as each, and the message the tiles are drawn from. It extends [ADR-0003](0003-one-retained-message-per-screen.md). Not the larger display's hardware, nor the months gone by of each tile, which is a message still to be designed. |

---

## Context

The owner has ordered a 7-inch board, 800 by 480, and does more than run and
ride: in winter, rowing, jumping rope and the gym. They named the fourteen
activities they see themself doing. Several have no distance.

## Options considered

**How the tiles are laid out.** Four equal tiles; running large with three
small ones; or four tall columns. The small tiles have no room for the year,
and the columns are cramped.

**Who knows the list.** If the display does, a change for the summer means
flashing it. If the backend does, the display draws what it is sent.

**How a race is known.** Garmin lets its owner mark one, and sends that with
the activity. Athlinks has official times and places, but needs a key and a
way to match its results to activities.

**How the message is cut.** A topic for each tile, or one for all. They are
shown together, and all of them come to about two kilobytes.

## Decision

**Four equal tiles to a page, each with the days since the last time and its
sums for the week, the month and the year. The owner chose the layout, the
activities and the first page.**

| Page | Tiles |
|---|---|
| 1 | Run, Gym, Row Indoor, Jumprope |
| 2 | Strength, Treadmill, Stair Stepper, Bike Indoor |
| 3 | Bike, MTB, Trail Run, Inline Skating |
| 4 | Pool Swim, Open Water, Triathlon |

- **An activity has one tile**, by Garmin's label for it. Run is running
  outdoors; the treadmill and trails have tiles of their own, and do not
  reset it.
- **Gym is days, not activities.** Any of Strength, Treadmill, Stair Stepper,
  Row Indoor and Bike Indoor makes its day a visit, and two of them on a day
  are one visit. The owner does these only at the gym.
- **Triathlon counts races**: a multisport activity with a swim, a ride and a
  run in it. Its legs still count in their own tiles.
- **A tile says when its last time was a race, and which.** A race is an
  activity the owner gave the event type "Race" in Garmin Connect, and its
  name is the activity's there. It stays until the next day with that
  activity.
- **Miles where there is distance, yards in the pool, and minutes** for the
  rower, the indoor bike, the stairs, strength and the rope.
- **The tiles are one retained message on `fitboard/display/tiles`**, sent
  with the others:

```json
{
  "date": "2027-01-09", "streak": 5, "read": "2027-01-09T08:45:12-05:00",
  "pages": [[
    {"id": "run", "name": "RUN", "unit": "mi", "color": "50c8a0",
     "days_since": 0, "race": "Harvest Moon 5K", "day": 3.11, "week": 12.4, "month": 21.75, "year": 21.75},
    {"id": "gym", "name": "GYM", "unit": "visits", "color": "ffaf5a",
     "days_since": 3, "day": 0, "week": 1, "month": 2, "year": 2}
  ]]
}
```

- `race` is left out when there was none.
- `date`, `streak`, `read` and `days_since` are as in ADR-0003. `unit` is
  `mi`, `yd`, `min`, `visits` or `races`.
- **The smaller display keeps its messages**, in which a run is still any run.
  They gain the same `race`, which it shows at its foot.

## Consequences

- **The list is changed in the backend**, and deployed. The display is not
  touched.
- **Race names are sent to the broker**, and can have a place in them, which
  ADR-0003's messages do not.
- **A race not marked in Garmin Connect is not known.** One older than a week
  is seen within a day of being marked.
- **A gym visit that was not recorded is not seen.**
- **The two displays can disagree about running**, by the treadmill and the
  trails.
- **Jumprope's label is assumed to be `jump_rope`** until the owner has
  recorded one.

## What would settle it

The owner accepting it, the tiles agreeing with Garmin Connect for a month,
and a recorded session of jumping rope showing in its tile.
