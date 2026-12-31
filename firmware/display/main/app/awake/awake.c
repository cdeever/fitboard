#include "awake.h"

static void wake(fb_awake_t *a, int64_t now_ms)
{
    a->asleep = false;
    a->since_ms = now_ms;
}

void fb_awake_init(fb_awake_t *a, int64_t sleep_after_ms, int64_t now_ms)
{
    *a = (fb_awake_t){.sleep_after_ms = sleep_after_ms, .since_ms = now_ms, .lost_ms = now_ms, .lost = true};
}

void fb_awake_touch(fb_awake_t *a, bool pressed, int64_t now_ms)
{
    if (pressed && a->pressed) {
        wake(a, now_ms);
    }
    a->pressed = pressed;
}

void fb_awake_link(fb_awake_t *a, bool up, int64_t now_ms)
{
    if (!up && !a->lost) {
        a->lost_ms = now_ms;
    }
    a->lost = !up;
}

void fb_awake_numbers(fb_awake_t *a, bool new_run, int64_t now_ms)
{
    // The first are what it stayed lit for; they are seen for a while too.
    if (new_run || !a->has_numbers) {
        wake(a, now_ms);
    }
    a->has_numbers = true;
}

bool fb_awake_tick(fb_awake_t *a, int64_t now_ms)
{
    if (!a->has_numbers || (a->lost && now_ms - a->lost_ms >= FB_LOST_FOR_MS)) {
        wake(a, now_ms);
    } else if (now_ms - a->since_ms >= a->sleep_after_ms) {
        a->asleep = true;
    }
    return a->asleep;
}
