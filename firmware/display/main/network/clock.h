// The time, from the network. The display needs it only to tell how old its
// numbers are, and runs without it (ADR-0004).
#pragma once

#include <stdint.h>

#include "esp_err.h"

// fb_clock_start asks the time servers the network offers over DHCP, and the
// one in Kconfig. Call it before WiFi starts, so that the offer is heard.
esp_err_t fb_clock_start(void);

// fb_clock_now is seconds since 1970, or 0 until a server has answered.
int64_t fb_clock_now(void);
