// What the display shows, as pixels.
//
// Pure C with nothing from ESP-IDF. The board has no memory for a whole
// frame, so it is drawn in bands a few rows high, in a buffer the caller
// owns. The same code draws to the panel and to the pictures the host tests
// save, which is how its look is judged without flashing anything.
//
// Pixels are RGB565 in the machine's own byte order. Swapping them for the
// panel is the display driver's business.
#pragma once

#include <stdbool.h>
#include <stdint.h>

#include "fonts.h"
#include "numbers.h"

#define FB_SCREEN_W 320
#define FB_SCREEN_H 240

// The tallest band fb_draw is asked for.
#define FB_BAND_ROWS 16

typedef enum {
    FB_LINK_UP,
    FB_LINK_NO_WIFI,
    FB_LINK_NO_BROKER,
} fb_link_t;

typedef struct {
    bool has_numbers; // false until a message has been read
    fb_numbers_t numbers;
    const fb_month_t *month; // a month gone by to show in its place, or NULL
    fb_link_t link;
    int64_t now; // seconds since 1970, or 0 when it is not known
    fb_sport_t sport;
} fb_view_t;

// fb_draw paints rows y0 to y0 + rows of the screen into band, which is
// FB_SCREEN_W wide.
void fb_draw(const fb_view_t *view, int y0, int rows, uint16_t *band);

int fb_text_width(const fb_font_t *font, const char *text);

// Miles as they are shown: tenths below 100, whole from there, and commas.
void fb_format_miles(char *out, size_t size, float miles);

// What the foot of the screen says the numbers are from: month/day, and a
// 24-hour clock.
void fb_format_as_of(char *out, size_t size, const fb_numbers_t *r);
