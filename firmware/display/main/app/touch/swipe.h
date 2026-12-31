// A finger moved across the screen, sideways or up and down (ADR-0006,
// ADR-0007).
//
// Pure C, told the time by its caller, and tested on a computer.
#pragma once

#include <stdbool.h>
#include <stdint.h>

// How far a finger must go, of 320 across and 240 down, and within how long.
#define FB_SWIPE_PX 60
#define FB_SWIPE_WITHIN_MS 1000

// A finger moving fast loses contact for a reading or two. Only this long
// without it is a finger lifted.
#define FB_LIFTED_MS 100

typedef enum {
    FB_SWIPE_NONE,
    FB_SWIPE_LEFT,
    FB_SWIPE_RIGHT,
    FB_SWIPE_UP,
    FB_SWIPE_DOWN,
} fb_swiped_t;

typedef struct {
    bool down;
    bool spent; // this touch has swiped, or woke the display: it does no more
    int x0, y0;
    int64_t down_ms, seen_ms;
} fb_swipe_t;

// fb_swipe_reading takes each reading of the touch panel, with where it was
// if it was pressed, and whether the display was dark. It returns a
// swipe once for each touch, at most: the way the finger went.
fb_swiped_t fb_swipe_reading(fb_swipe_t *s, bool pressed, int x, int y, bool dark, int64_t now_ms);
