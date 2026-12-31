// Whether the display is lit (ADR-0005).
//
// Pure C, told the time by its caller, and tested on a computer.
#pragma once

#include <stdbool.h>
#include <stdint.h>

// A connection must be lost for this long before it lights the display.
#define FB_LOST_FOR_MS (60 * 1000)

typedef struct {
    int64_t sleep_after_ms;
    int64_t since_ms; // when it last had a reason to be lit
    int64_t lost_ms;  // when the connection was lost, if it is
    bool lost;
    bool has_numbers;
    bool pressed; // the last reading, which one more makes a touch
    bool asleep;
} fb_awake_t;

// fb_awake_init starts it lit, with no connection and no numbers yet.
void fb_awake_init(fb_awake_t *a, int64_t sleep_after_ms, int64_t now_ms);

// fb_awake_touch takes each reading of the touch panel. Two in a row make a
// touch: one alone may be noise.
void fb_awake_touch(fb_awake_t *a, bool pressed, int64_t now_ms);

void fb_awake_link(fb_awake_t *a, bool up, int64_t now_ms);

// fb_awake_numbers says that a message came, and whether it has a new run
// or ride.
void fb_awake_numbers(fb_awake_t *a, bool is_new, int64_t now_ms);

// fb_awake_tick says whether the display should be asleep now.
bool fb_awake_tick(fb_awake_t *a, int64_t now_ms);
