// A finger moved sideways across the screen (ADR-0006).
//
// Pure C, told the time by its caller, and tested on a computer.
#pragma once

#include <stdbool.h>
#include <stdint.h>

// How far across a finger must go, of 320, and within how long.
#define FB_SWIPE_PX 60
#define FB_SWIPE_WITHIN_MS 1000

// A finger moving fast loses contact for a reading or two. Only this long
// without it is a finger lifted.
#define FB_LIFTED_MS 100

typedef struct {
    bool down;
    bool spent; // this touch has swiped, or woke the display: it does no more
    int x0, y0;
    int64_t down_ms, seen_ms;
} fb_swipe_t;

// fb_swipe_reading takes each reading of the touch panel, with where it was
// if it was pressed, and whether the display was dark. It returns -1 for a
// swipe to the left, 1 for one to the right, once for each touch, and 0.
int fb_swipe_reading(fb_swipe_t *s, bool pressed, int x, int y, bool dark, int64_t now_ms);
