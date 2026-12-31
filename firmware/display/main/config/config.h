// Values that are properties of the program. What an owner would change is in
// Kconfig (idf.py menuconfig).
#pragma once

#include "sdkconfig.h"

// The running screen's message, retained (ADR-0003).
#define FB_TOPIC_RUNNING CONFIG_FB_TOPIC_PREFIX "/display/running"

// The months gone by, retained (ADR-0006).
#define FB_TOPIC_MONTHS CONFIG_FB_TOPIC_PREFIX "/display/running-months"

// The display's key events: `<tenant>/log/<device>`, Deevnet IoTaaS's shape.
#define FB_TOPIC_LOG CONFIG_FB_TOPIC_PREFIX "/log/" CONFIG_FB_DISPLAY_ID

// The larger of the two, the months, is about two kilobytes.
#define FB_MAX_MESSAGE_BYTES 4096

#define FB_EVENT_QUEUE_LEN 16

// How often the touch panel is asked whether it is being touched.
#define FB_TOUCH_POLL_MS 20

// How often the display reports its signal and free memory.
#define FB_HEALTH_INTERVAL_MS (5 * 60 * 1000)
