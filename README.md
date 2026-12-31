# fitboard

A small stand-alone Wi-Fi display that shows how much its owner has
exercised, and how long it has been since they last did. A backend service
reads the activities from Garmin, does the sums, and sends the finished
numbers to the display.

```
Garmin ──▶ fitboardd ──▶ MQTT broker ──▶ display
```

The first version is built and running, since 2026-12-31: one screen, for
running. It shows the miles for the day, week, month and year, the days since
the last run, and the active-day streak.

| | |
|---|---|
| [`services/fitboardd`](services/fitboardd/README.md) | the backend: reads Garmin, does the sums, sends the numbers |
| [`firmware/display`](firmware/display/README.md) | the display: an ESP32 with a 320 x 240 screen |
| [`infra`](infra/README.md) | the Deevnet tenant they run on, in Terraform |
| [`docs`](docs/content/docs/architecture/) | [the proposal](docs/content/docs/architecture/proposals/fitboard.md), and [the decisions](docs/content/docs/architecture/decisions/_index.md) |
