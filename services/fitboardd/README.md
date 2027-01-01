# fitboardd

Fitboard's backend. It copies the owner's activities from Garmin's
Personal API into a SQLite file, works out the six numbers each sport's screen
shows, running's and biking's, and sends them to the MQTT broker for the display.

```bash
make check                          # no test calls Garmin
make once                           # read once, into fitboard.db
make show                           # each sport's six numbers; ON=2026-07-04 for a past day
make run                            # keep reading
```

| Setting | |
|---|---|
| `FB_GARMIN_KEY_FILE` | the file holding the Personal API key, and nothing else |
| `FB_DB` | the SQLite file; made if missing, and safe to delete |
| `FB_TZ` | the owner's time zone, such as `America/New_York`; the machine's unless set |
| `FB_POLL` | how often Garmin is asked; 15m unless set, 1m at least |
| `FB_MQTT_ADDRESS` | the broker, as `host:port`; nothing is sent unless set, and then the rest are needed |
| `FB_MQTT_USERNAME`, `FB_MQTT_PASSWORD_FILE` | the broker account |
| `FB_MQTT_CA_FILE` | the root certificate the broker's chains to |
| `FB_MQTT_TOPIC` | where the running screen's message goes, ending in `/running`; the others go beside it, as `running-months`, `biking`, `biking-months` and `tiles` |

- **The last seven days are read each time, and the whole history once a
  day**, so an activity corrected or deleted in Garmin Connect follows here.
  A store never filled gets the whole history first.
- **A multisport activity is kept with its legs.** Garmin lists a triathlon as
  one activity; the run in it is counted as a run.
- **A race is an activity with the event type "Race"** in Garmin Connect, and
  is called what it is called there.
- **The larger display's tiles are listed in `internal/tiles/tiles.go`**: change
  them there, and deploy.
- **An activity belongs to the date where it happened**, as in Garmin Connect.
- **A read is kept whole or not at all.** If Garmin fails partway, what was
  there stays.
- **The key and the token are never logged.** The token is held in memory.

## On the workload

```bash
make deploy                         # build, install under systemd, restart
make key                            # asks for the Garmin key; again when it is renewed
make status                         # the service, and the numbers from its store
make logs
```

`HOST=` names another machine.

The Garmin key is in the tenant's OpenBao namespace
([`infra/secrets.tf`](../../infra/secrets.tf)). OpenBao Agent on the workload
fetches it into `/run`, which is memory, and `fitboardd` is restarted when it
changes. After `make key`, commit `infra/garmin-key.version`. A rebuilt
workload starts empty: `make deploy` brings it back, and the store fills
itself from Garmin.

The messages, and when they are sent:
[ADR-0003](../../docs/content/docs/architecture/decisions/0003-one-retained-message-per-screen.md),
[ADR-0006](../../docs/content/docs/architecture/decisions/0006-past-months-by-swiping.md),
[ADR-0007](../../docs/content/docs/architecture/decisions/0007-biking-below-running.md),
[ADR-0008](../../docs/content/docs/architecture/decisions/0008-a-tile-for-each-activity.md).

Why it is Go and SQLite:
[ADR-0001](../../docs/content/docs/architecture/decisions/0001-the-backend-is-one-go-program.md),
[ADR-0002](../../docs/content/docs/architecture/decisions/0002-activities-are-kept-in-sqlite.md).
