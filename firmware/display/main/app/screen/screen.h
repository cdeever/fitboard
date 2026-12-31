// What is on the panel: the last message, the state of the connection, and
// the time, drawn again when what they look like changes.
#pragma once

#include "draw.h"
#include "esp_err.h"

// fb_screen_start draws the first screen, lights the panel and keeps it true.
esp_err_t fb_screen_start(void);

// Both are safe from any task and return at once.
void fb_screen_running(const fb_running_t *running);
void fb_screen_link(fb_link_t link);
