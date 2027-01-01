#include "draw.h"

#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
    uint8_t r, g, b;
} rgb_t;

static const rgb_t GROUND = {12, 14, 20};
static const rgb_t LINE = {44, 50, 62};
static const rgb_t WHITE = {255, 255, 255};
static const rgb_t LABEL = {150, 160, 178};
static const rgb_t ACCENT = {80, 200, 160};
static const rgb_t BIKING = {100, 170, 255};
static const rgb_t AMBER = {255, 176, 32};
static const rgb_t GOLD = {255, 205, 70};
static const rgb_t RED = {255, 72, 64};

// A band and the rows of the screen it holds.
typedef struct {
    uint16_t *pixels;
    int y0, rows;
} band_t;

typedef enum { LEFT, CENTER, RIGHT } align_t;

#define MARGIN 14
#define RIGHT_EDGE (FB_SCREEN_W - MARGIN)

// The days since the last run, in the left of the screen.
#define SINCE_X 72
#define SINCE_W 124

// The miles, in the right of it.
#define MILES_LEFT 152
#define MILES_TOP 74 // the first row's baseline
#define MILES_STEP 37

#define HEAD_Y 27
#define FOOT_Y 226

// blend lays color over a pixel, covering a of 15 parts of it.
static void blend(uint16_t *pixel, rgb_t color, int a)
{
    int r = (*pixel >> 11) & 0x1F, g = (*pixel >> 5) & 0x3F, b = *pixel & 0x1F;
    r += ((color.r >> 3) - r) * a / 15;
    g += ((color.g >> 2) - g) * a / 15;
    b += ((color.b >> 3) - b) * a / 15;
    *pixel = (uint16_t)((r << 11) | (g << 5) | b);
}

static void box(const band_t *band, int x, int y, int w, int h, rgb_t color)
{
    for (int row = y; row < y + h; row++) {
        if (row < band->y0 || row >= band->y0 + band->rows) {
            continue;
        }
        for (int col = x; col < x + w; col++) {
            if (col >= 0 && col < FB_SCREEN_W) {
                blend(&band->pixels[(row - band->y0) * FB_SCREEN_W + col], color, 15);
            }
        }
    }
}

static void disc(const band_t *band, float cx, float cy, float radius, rgb_t color)
{
    for (int row = 0; row < band->rows; row++) {
        float dy = (float)(band->y0 + row) + 0.5f - cy;
        if (fabsf(dy) > radius + 1) {
            continue;
        }
        for (int x = (int)(cx - radius) - 1; x <= (int)(cx + radius) + 1; x++) {
            float dx = (float)x + 0.5f - cx;
            float cover = radius + 0.5f - sqrtf(dx * dx + dy * dy);
            if (cover > 0 && x >= 0 && x < FB_SCREEN_W) {
                blend(&band->pixels[row * FB_SCREEN_W + x], color, cover >= 1 ? 15 : (int)(cover * 15));
            }
        }
    }
}

static const fb_glyph_t *glyph(const fb_font_t *font, char ch)
{
    for (int i = 0; i < font->count; i++) {
        if (font->glyphs[i].ch == ch) {
            return &font->glyphs[i];
        }
    }
    return NULL; // drawn as nothing
}

int fb_text_width(const fb_font_t *font, const char *text)
{
    int w = 0;
    for (; *text != '\0'; text++) {
        const fb_glyph_t *g = glyph(font, *text);
        w += g != NULL ? g->advance : 0;
    }
    return w;
}

static void text(const band_t *band, const fb_font_t *font, int x, int baseline, align_t align,
                 rgb_t color, const char *s)
{
    if (align != LEFT) {
        int w = fb_text_width(font, s);
        x -= align == RIGHT ? w : w / 2;
    }
    for (; *s != '\0'; s++) {
        const fb_glyph_t *g = glyph(font, *s);
        if (g == NULL) {
            continue;
        }
        int stride = (g->w + 1) / 2;
        for (int row = 0; row < g->h; row++) {
            int y = baseline + g->top + row - band->y0;
            if (y < 0 || y >= band->rows) {
                continue;
            }
            const uint8_t *from = font->pixels + g->at + row * stride;
            for (int col = 0; col < g->w; col++) {
                int px = x + g->left + col;
                int a = col % 2 == 0 ? from[col / 2] >> 4 : from[col / 2] & 0x0F;
                if (a != 0 && px >= 0 && px < FB_SCREEN_W) {
                    blend(&band->pixels[y * FB_SCREEN_W + px], color, a);
                }
            }
        }
        x += g->advance;
    }
}

void fb_format_miles(char *out, size_t size, float miles)
{
    // Tenths first: 99.96 is shown as 100, not as 100.0.
    long tenths = lroundf(miles * 10);
    if (tenths < 1000) {
        snprintf(out, size, "%ld.%ld", tenths / 10, tenths % 10);
        return;
    }
    long whole = lroundf(miles);
    if (whole < 1000) {
        snprintf(out, size, "%ld", whole);
    } else {
        snprintf(out, size, "%ld,%03ld", whole / 1000, whole % 1000);
    }
}

void fb_format_as_of(char *out, size_t size, const fb_numbers_t *r)
{
    fb_date_t d;
    int h, m;
    fb_numbers_read_at(r, &d, &h, &m);
    snprintf(out, size, "as of %d/%d %02d:%02d", d.month, d.day, h, m);
}

// What is said of each sport.
static const struct {
    const char *title;
    rgb_t color;
    const char *last, *none, *count;
} WORDS[FB_SPORTS] = {
    [FB_RUNNING] = {"RUNNING", ACCENT, "last run", "no runs", "RUNS"},
    [FB_BIKING] = {"BIKING", BIKING, "last ride", "no rides", "RIDES"},
};

static void draw_since(const band_t *band, fb_sport_t sport, const fb_numbers_t *r)
{
    char n[12] = "-";
    if (r->ever) {
        snprintf(n, sizeof(n), "%d", r->days_since);
    }
    const fb_font_t *font = &fb_font_huge;
    if (fb_text_width(font, n) > SINCE_W) {
        font = &fb_font_large;
    }
    if (fb_text_width(font, n) > SINCE_W) {
        font = &fb_font_number;
    }
    // Whatever its size, its middle stays where it was.
    text(band, font, SINCE_X, 103 + font->digit_height / 2, CENTER, WHITE, n);
    text(band, &fb_font_text, SINCE_X, 176, CENTER, LABEL,
         !r->ever ? WORDS[sport].none : r->days_since == 1 ? "day since" : "days since");
    text(band, &fb_font_text, SINCE_X, 196, CENTER, LABEL, r->ever ? WORDS[sport].last : "yet");
}

static const char *const MONTHS[] = {"JAN", "FEB", "MAR", "APR", "MAY", "JUN",
                                     "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"};

static void draw_row(const band_t *band, int i, const char *label, const char *n, const char *unit)
{
    int y = MILES_TOP + i * MILES_STEP;
    int unit_w = fb_text_width(&fb_font_text, unit);
    text(band, &fb_font_text, MILES_LEFT, y, LEFT, LABEL, label);
    text(band, &fb_font_text, RIGHT_EDGE, y, RIGHT, LABEL, unit);
    // The numbers line up over "mi", and make room for a longer unit.
    text(band, &fb_font_number, RIGHT_EDGE - (unit_w + 4 > 22 ? unit_w + 4 : 22), y, RIGHT, WHITE, n);
}

static void draw_month(const band_t *band, fb_sport_t sport, const fb_month_t *m)
{
    char n[16];
    fb_format_miles(n, sizeof(n), m->miles);
    const fb_font_t *font = &fb_font_medium;
    if (strchr(n, ',') != NULL || fb_text_width(font, n) > SINCE_W) {
        font = &fb_font_number;
    }
    text(band, font, SINCE_X, 103 + font->digit_height / 2, CENTER, WHITE, n);
    text(band, &fb_font_text, SINCE_X, 176, CENTER, LABEL, "miles");

    snprintf(n, sizeof(n), "%d", m->count);
    draw_row(band, 0, WORDS[sport].count, n, "");
    fb_format_miles(n, sizeof(n), m->longest_mi);
    draw_row(band, 1, "LONG", n, "mi"); // "LONGEST" leaves no room for 26.2
    snprintf(n, sizeof(n), "%d", m->active);
    draw_row(band, 2, "ACTIVE", n, m->active == 1 ? "day" : "days");
    fb_format_miles(n, sizeof(n), m->year_mi);
    draw_row(band, 3, "YEAR", n, "mi");
}

static void draw_miles(const band_t *band, const fb_numbers_t *r)
{
    const struct {
        const char *label;
        float miles;
    } rows[] = {{"TODAY", r->day_mi}, {"WEEK", r->week_mi}, {"MONTH", r->month_mi}, {"YEAR", r->year_mi}};
    for (int i = 0; i < 4; i++) {
        char n[16];
        fb_format_miles(n, sizeof(n), rows[i].miles);
        draw_row(band, i, rows[i].label, n, "mi");
    }
}

static void draw_link(const band_t *band, fb_link_t link)
{
    if (link == FB_LINK_UP) {
        return;
    }
    // In words as well: red and amber are not told apart by every eye.
    rgb_t color = link == FB_LINK_NO_WIFI ? RED : AMBER;
    disc(band, RIGHT_EDGE - 5, FOOT_Y - 6, 5, color);
    text(band, &fb_font_text, RIGHT_EDGE - 16, FOOT_Y, RIGHT, color,
         link == FB_LINK_NO_WIFI ? "no WiFi" : "no broker");
}

// draw_race puts a flag and the race's name at the right of the foot, cut to
// what is left beside "as of", which ends at from.
static void draw_race(const band_t *band, int from, const char *race)
{
    const int flag_w = 16, gap = 12;
    int room = RIGHT_EDGE - flag_w - gap - from;
    char name[sizeof(((fb_numbers_t *)0)->race) + 4];
    size_t n = strlen(race);
    snprintf(name, sizeof(name), "%s", race);
    while (fb_text_width(&fb_font_text, name) > room && n > 0) {
        n--;
        while (n > 0 && race[n - 1] == ' ') {
            n--;
        }
        snprintf(name, sizeof(name), "%.*s...", (int)n, race);
    }
    text(band, &fb_font_text, RIGHT_EDGE, FOOT_Y, RIGHT, WHITE, name);

    int x = RIGHT_EDGE - fb_text_width(&fb_font_text, name) - flag_w;
    box(band, x, FOOT_Y - 14, 2, 15, GOLD);
    for (int i = 0; i < 8; i++) {
        box(band, x + 2, FOOT_Y - 14 + i, 9 - 2 * abs(i * 2 - 7) / 7, 1, GOLD);
    }
}

void fb_draw(const fb_view_t *view, int y0, int rows, uint16_t *pixels)
{
    band_t band = {pixels, y0, rows};
    memset(pixels, 0, (size_t)rows * FB_SCREEN_W * sizeof(*pixels));
    box(&band, 0, y0, FB_SCREEN_W, rows, GROUND);

    text(&band, &fb_font_text, MARGIN, HEAD_Y, LEFT, WORDS[view->sport].color, WORDS[view->sport].title);
    box(&band, MARGIN, 38, FB_SCREEN_W - 2 * MARGIN, 1, LINE);
    box(&band, MARGIN, 206, FB_SCREEN_W - 2 * MARGIN, 1, LINE);
    draw_link(&band, view->link);

    if (!view->has_numbers) {
        text(&band, &fb_font_text, FB_SCREEN_W / 2, 128, CENTER, LABEL, "Waiting for the numbers");
        return;
    }

    const fb_numbers_t *r = &view->numbers;
    char line[48];
    if (view->month != NULL) {
        snprintf(line, sizeof(line), "%s %d", MONTHS[(view->month->month - 1) % 12], view->month->year);
        text(&band, &fb_font_text, RIGHT_EDGE, HEAD_Y, RIGHT, WHITE, line);
        draw_month(&band, view->sport, view->month);
    } else {
        if (r->streak > 0) {
            snprintf(line, sizeof(line), "%d-day streak", r->streak);
        } else {
            snprintf(line, sizeof(line), "no streak");
        }
        text(&band, &fb_font_text, RIGHT_EDGE, HEAD_Y, RIGHT, r->streak > 0 ? WHITE : LABEL, line);
        draw_since(&band, view->sport, r);
        draw_miles(&band, r);
    }

    bool old = fb_numbers_is_old(r, view->now);
    fb_format_as_of(line, sizeof(line), r);
    text(&band, &fb_font_text, MARGIN, FOOT_Y, LEFT, old ? AMBER : LABEL, line);
    // Trouble with the link is said in the same place, and matters more.
    if (view->month == NULL && r->race[0] != '\0' && view->link == FB_LINK_UP) {
        draw_race(&band, MARGIN + fb_text_width(&fb_font_text, line), r->race);
    }
}
