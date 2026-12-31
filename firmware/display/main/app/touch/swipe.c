#include "swipe.h"

#include <stdlib.h>

int fb_swipe_reading(fb_swipe_t *s, bool pressed, int x, int y, bool dark, int64_t now_ms)
{
    if (s->down && now_ms - s->seen_ms > FB_LIFTED_MS) {
        s->down = false;
    }
    if (!pressed) {
        return 0;
    }
    s->seen_ms = now_ms;
    if (!s->down) {
        *s = (fb_swipe_t){.down = true, .spent = dark, .x0 = x, .y0 = y, .down_ms = now_ms, .seen_ms = now_ms};
        return 0;
    }
    if (dark) {
        s->spent = true;
    }
    int dx = x - s->x0, dy = y - s->y0;
    if (s->spent || abs(dx) < FB_SWIPE_PX || abs(dx) < 2 * abs(dy)) {
        return 0;
    }
    s->spent = true;
    if (now_ms - s->down_ms > FB_SWIPE_WITHIN_MS) {
        return 0; // a finger resting, and drifting
    }
    return dx < 0 ? -1 : 1;
}
