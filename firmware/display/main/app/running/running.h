// The running screen's message (ADR-0003), and whether its numbers are old.
//
// Pure C but for cJSON, and tested on a computer.
#pragma once

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

typedef struct {
    int year, month, day;
} fb_date_t;

typedef struct {
    fb_date_t date; // the day the numbers are for
    float day_mi, week_mi, month_mi, year_mi;
    bool ever_ran;  // false: days_since says nothing
    int days_since;
    int streak;
    int64_t read;    // when Garmin last answered, in seconds since 1970
    int read_offset; // the owner's offset from UTC then, in seconds
} fb_running_t;

// Garmin is read every fifteen minutes. This is four in a row missed.
#define FB_OLD_AFTER_S (60 * 60)

// fb_running_parse reads a message into *out. It returns false, and leaves
// *out alone, for anything that is not a whole one: the screen then keeps
// what it had. Fields it does not know are ignored.
bool fb_running_parse(const char *json, size_t len, fb_running_t *out);

// fb_running_is_old says whether the numbers should be shown as old. now is
// seconds since 1970, or 0 when the display does not know the time.
bool fb_running_is_old(const fb_running_t *r, int64_t now);

// fb_running_read_at gives the date and time of `read` on the owner's clock.
void fb_running_read_at(const fb_running_t *r, fb_date_t *date, int *hour, int *minute);
