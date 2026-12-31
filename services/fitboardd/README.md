# fitboardd

Fitboard's backend. So far it is the Garmin reader: it copies the owner's
activities from Garmin's Personal API into a SQLite file, and the six numbers
the running screen shows. The broker comes next.

```bash
make check                          # no test calls Garmin
make once                           # read once, into fitboard.db
make show                           # the six numbers; ON=2026-07-04 for a past day
make run                            # keep reading
```

| Setting | |
|---|---|
| `FB_GARMIN_KEY_FILE` | the file holding the Personal API key, and nothing else |
| `FB_DB` | the SQLite file; made if missing, and safe to delete |
| `FB_TZ` | the owner's time zone, such as `America/New_York`; the machine's unless set |
| `FB_POLL` | how often Garmin is asked; 15m unless set, 1m at least |

- **The last seven days are read each time, and the whole history once a
  day**, so an activity corrected or deleted in Garmin Connect follows here.
  A store never filled gets the whole history first.
- **A multisport activity is kept as its legs.** Garmin lists a triathlon as
  one activity; the run in it is counted as a run.
- **An activity belongs to the date where it happened**, as in Garmin Connect.
- **A read is kept whole or not at all.** If Garmin fails partway, what was
  there stays.
- **The key and the token are never logged.** The token is held in memory.

Why it is Go and SQLite:
[ADR-0001](../../docs/content/docs/architecture/decisions/0001-the-backend-is-one-go-program.md),
[ADR-0002](../../docs/content/docs/architecture/decisions/0002-activities-are-kept-in-sqlite.md).
