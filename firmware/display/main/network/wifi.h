// Copied from the cover screen in github.com/cdeever/eds (ADR-0004): a fix to
// one is owed to the other.
//
// Station-mode WiFi.
//
// The display joins Deevnet IoTaaS's IoT network with the tenant's own key.
#pragma once

#include <stdbool.h>

#include "esp_err.h"

// fb_wifi_start connects and returns once an IP has been obtained, or after
// the connection has failed enough times to be worth reporting. It keeps
// retrying in the background either way - a screen that gives up needs someone
// to walk over and power-cycle it.
esp_err_t fb_wifi_start(void);

// fb_wifi_rssi is the signal from the access point in dBm, or 0 when the
// screen is not associated.
int fb_wifi_rssi(void);

// fb_wifi_ip is the screen's address as text, or "" before it has one.
const char *fb_wifi_ip(void);

// fb_wifi_connected is whether the screen holds an address right now.
bool fb_wifi_connected(void);
