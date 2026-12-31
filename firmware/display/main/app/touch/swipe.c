#include "swipe.h"

#include <stdlib.h>

fb_swiped_t fb_swipe_reading(fb_swipe_t *s, bool pressed, int x, int y, bool dark, int64_t now_ms)
{
    if (s->down && now_ms - s->seen_ms > FB_LIFTED_MS) {
        s->down = false;
    }
    if (!pressed) {
        return FB_SWIPE_NONE;
    }
    s->seen_ms = now_ms;
    if (!s->down) {
        *s = (fb_swipe_t){.down = true, .spent = dark, .x0 = x, .y0 = y, .down_ms = now_ms, .seen_ms = now_ms};
        return FB_SWIPE_NONE;
    }
    if (dark) {
        s->spent = true;
    }
    int dx = x - s->x0, dy = y - s->y0;
    bool across = abs(dx) >= FB_SWIPE_PX && abs(dx) >= 2 * abs(dy);
    bool upright = abs(dy) >= FB_SWIPE_PX && abs(dy) >= 2 * abs(dx);
    if (s->spent || (!across && !upright)) {
        return FB_SWIPE_NONE;
    }
    s->spent = true;
    if (now_ms - s->down_ms > FB_SWIPE_WITHIN_MS) {
        return FB_SWIPE_NONE; // a finger resting, and drifting
    }
    if (across) {
        return dx < 0 ? FB_SWIPE_LEFT : FB_SWIPE_RIGHT;
    }
    return dy < 0 ? FB_SWIPE_UP : FB_SWIPE_DOWN;
}
