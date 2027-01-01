# display

Fitboard's display: an ESP32-2432S028R, a 2.8-inch, 320 x 240 board. It draws
running and biking from four retained messages
([ADR-0003](../../docs/content/docs/architecture/decisions/0003-one-retained-message-per-screen.md),
[ADR-0006](../../docs/content/docs/architecture/decisions/0006-past-months-by-swiping.md),
[ADR-0007](../../docs/content/docs/architecture/decisions/0007-biking-below-running.md))
and does no sums of its own. It started as a copy of EdS's cover screen
([ADR-0004](../../docs/content/docs/architecture/decisions/0004-the-display-starts-from-the-cover-screen.md)).

```bash
make test                           # needs only a C compiler
make pictures                       # the screens, as BMP files

. ~/.espressif/tools/activate_idf_v6.1.sh
make build
make board PORT=/dev/cu.usbserial-…     # is it the right one?
make backup PORT=…                      # once: what it came with
make flash PORT=…
make provision PORT=…                   # WiFi, broker account and CA, from infra/
make monitor PORT=…
```

- **Nothing is compiled in.** The WiFi key and the broker password are written
  to a partition of their own by `make provision`, and have no build option.
- **It keeps its last numbers** when anything is out of reach, and says so:
  "no WiFi" or "no broker" in the corner, and an amber "as of" once the
  numbers are old.
- **It goes dark after five minutes**
  ([ADR-0005](../../docs/content/docs/architecture/decisions/0005-the-display-sleeps-until-touched.md)).
  A touch lights it, and so do a new run or ride and a connection lost for a minute.
- **A flag and a name at the foot** mean the last run or ride was a race.
- **A swipe up goes to biking**, pulling it in from below, and one down goes
  back to running.
- **A swipe to the right goes back a month**, up to twenty-four, pulling it in
  from the left, and one to the left comes forward, in both. The running screen comes back when the display sleeps.
- **The time** comes from the servers the network offers, or `pool.ntp.org`.
  Without one, numbers are found to be old only at midnight.

## If the picture is wrong

In `make menuconfig`, under *Fitboard display → Panel*: upside down, red and
blue swapped, or like a photographic negative each has a setting. If it wakes
by itself or wants a fingernail, that is *Touch → Pressure that counts as a
touch*.

## Events

To `fitboard/log/display-1`: `system.boot`, `wifi.connected`,
`wifi.disconnected`, `mqtt.connected`, `mqtt.disconnected`, `mqtt.refused`,
`clock.set`, `screen.asleep`, `screen.awake`, `numbers.rejected` (a message it could not read), and
`display.health` every five minutes.

## The text

Barlow Semi Condensed, under the [SIL Open Font License](tools/fonts/OFL.txt),
as bitmaps in `main/app/ui/fonts.c`. `tools/make_fonts.py` makes them.
