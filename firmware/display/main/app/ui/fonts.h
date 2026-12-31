// The display's text, as bitmaps made by tools/make_fonts.py.
#pragma once

#include <stdint.h>

typedef struct {
    char ch;
    uint32_t at; // where its pixels start: 4 bits each, rows on whole bytes
    uint8_t w, h;
    int8_t left;
    int16_t top; // from the baseline, up is negative
    uint8_t advance;
} fb_glyph_t;

typedef struct {
    const uint8_t *pixels;
    const fb_glyph_t *glyphs; // in order of ch
    int count;
    int digit_height;
} fb_font_t;

extern const fb_font_t fb_font_huge;   // digits and '-'
extern const fb_font_t fb_font_large;  // digits and '-'
extern const fb_font_t fb_font_medium; // digits and '.'
extern const fb_font_t fb_font_number; // digits, all one width, and ".,-"
extern const fb_font_t fb_font_text;   // printable ASCII
