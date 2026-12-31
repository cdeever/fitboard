// What is on the panel: the last messages, the state of the connection, and
// the time, drawn again when what they look like changes, and dark when
// there has been no reason to look (ADR-0005).
#pragma once

#include "draw.h"
#include "esp_err.h"

// fb_screen_start draws the first screen, lights the panel and keeps it true.
esp_err_t fb_screen_start(void);

// All are safe from any task and return at once.
void fb_screen_numbers(fb_sport_t sport, const fb_numbers_t *numbers);
void fb_screen_months(fb_sport_t sport, const fb_months_t *months);
void fb_screen_link(fb_link_t link);
