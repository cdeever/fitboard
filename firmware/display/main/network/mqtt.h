// The broker: two retained messages read, and the display's events sent.
#pragma once

#include "esp_err.h"

// fb_mqtt_start dials the broker and keeps dialing. WiFi need not be up.
esp_err_t fb_mqtt_start(void);
