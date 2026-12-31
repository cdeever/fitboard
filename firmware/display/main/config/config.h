// Values that are properties of the program. What an owner would change is in
// Kconfig (idf.py menuconfig).
#pragma once

#include "sdkconfig.h"

// Each sport's numbers now, and its months gone by, all retained (ADR-0003,
// ADR-0006, ADR-0007).
#define FB_TOPIC_RUNNING CONFIG_FB_TOPIC_PREFIX "/display/running"
#define FB_TOPIC_RUNNING_MONTHS CONFIG_FB_TOPIC_PREFIX "/display/running-months"
#define FB_TOPIC_BIKING CONFIG_FB_TOPIC_PREFIX "/display/biking"
#define FB_TOPIC_BIKING_MONTHS CONFIG_FB_TOPIC_PREFIX "/display/biking-months"

// The display's key events: `<tenant>/log/<device>`, Deevnet IoTaaS's shape.
#define FB_TOPIC_LOG CONFIG_FB_TOPIC_PREFIX "/log/" CONFIG_FB_DISPLAY_ID

// The larger kind, the months, is about two kilobytes.
#define FB_MAX_MESSAGE_BYTES 4096

#define FB_EVENT_QUEUE_LEN 16

// How often the touch panel is asked whether it is being touched.
#define FB_TOUCH_POLL_MS 20

// How often the display reports its signal and free memory.
#define FB_HEALTH_INTERVAL_MS (5 * 60 * 1000)
