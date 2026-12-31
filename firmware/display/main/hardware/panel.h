// Copied from the cover screen in github.com/cdeever/eds (ADR-0004): a fix to
// one is owed to the other.
//
// The panel: an ILI9341, 320 x 240 on its side, on a SPI bus of its own.
//
// It is drawn in bands, never as a frame - see draw.h for why. This is the
// part that knows the panel wants its 16-bit pixels most significant byte
// first, which the drawing code does not.
#pragma once

#include <stdint.h>

#include "esp_err.h"

// fb_panel_init brings the panel up, dark. The backlight stays off until
// fb_panel_light, so the first thing seen is a picture and not whatever the
// panel's memory held at power-on.
esp_err_t fb_panel_init(void);

// fb_panel_band returns the one band buffer: FB_SCREEN_W x FB_BAND_ROWS
// pixels, in memory the SPI driver can send from.
uint16_t *fb_panel_band(void);

// fb_panel_push sends the first `rows` rows of the band buffer to the panel
// at row y, and returns when they have gone. The buffer's contents are spent
// by it: the bytes are swapped in place.
esp_err_t fb_panel_push(int y, int rows);

void fb_panel_light(void);

// fb_panel_sleep turns the backlight off and puts the panel to sleep.
// fb_panel_wake wakes the panel, still dark, to be drawn and then lit with
// fb_panel_light. Each takes the panel's 120 ms to settle.
void fb_panel_sleep(void);
void fb_panel_wake(void);
