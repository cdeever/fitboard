// The fitboard display: shows how much its owner has run, and how long it has
// been since the last one.
//
// It draws one retained message from the broker and does no sums of its own
// (ADR-0003). What it keeps from EdS's cover screen is in ADR-0004.

#include <stdio.h>

#include "clock.h"
#include "credentials.h"
#include "esp_app_desc.h"
#include "esp_event.h"
#include "esp_log.h"
#include "esp_netif.h"
#include "esp_system.h"
#include "event_log.h"
#include "mqtt.h"
#include "nvs_flash.h"
#include "panel.h"
#include "screen.h"
#include "touch.h"
#include "wifi.h"

static const char *TAG = "display";

// Why the screen started, in words.
static const char *reset_reason(void)
{
    switch (esp_reset_reason()) {
    case ESP_RST_POWERON:
        return "power";
    case ESP_RST_SW:
        return "software";
    case ESP_RST_PANIC:
        return "panic";
    case ESP_RST_INT_WDT:
    case ESP_RST_TASK_WDT:
    case ESP_RST_WDT:
        return "watchdog";
    case ESP_RST_BROWNOUT:
        return "brownout";
    case ESP_RST_DEEPSLEEP:
        return "sleep";
    case ESP_RST_EXT:
        return "reset pin";
    default:
        return "unknown";
    }
}

void app_main(void)
{
    esp_err_t err = nvs_flash_init();
    if (err == ESP_ERR_NVS_NO_FREE_PAGES || err == ESP_ERR_NVS_NEW_VERSION_FOUND) {
        ESP_ERROR_CHECK(nvs_flash_erase());
        err = nvs_flash_init();
    }
    ESP_ERROR_CHECK(err);

    // First, so everything after it can be recorded.
    if (fb_event_log_init() != ESP_OK) {
        ESP_LOGW(TAG, "no memory for the event log; running without it");
    }

    const esp_app_desc_t *app = esp_app_get_description();
    char extra[128];
    snprintf(extra, sizeof(extra), "\"reason\":\"%s\",\"firmware\":\"%s\",\"idf\":\"%s\"",
             reset_reason(), app->version, app->idf_ver);
    esp_reset_reason_t why = esp_reset_reason();
    bool crashed = why == ESP_RST_PANIC || why == ESP_RST_INT_WDT || why == ESP_RST_TASK_WDT ||
                   why == ESP_RST_WDT || why == ESP_RST_BROWNOUT;
    fb_event_log_with(crashed ? FB_EVENT_ERROR : FB_EVENT_INFO, "system.boot", extra,
                      "Started after %s, firmware %s", reset_reason(), app->version);

    // Before WiFi or MQTT: both read through this, and an unprovisioned
    // screen carries on with no keys rather than refusing to boot.
    ESP_ERROR_CHECK(credentials_load());

    // The panel before the network: a display that is lit and waiting is
    // plainly working.
    ESP_ERROR_CHECK(fb_panel_init());
    ESP_ERROR_CHECK(fb_touch_init());
    ESP_ERROR_CHECK(fb_screen_start());

    ESP_ERROR_CHECK(esp_netif_init());
    ESP_ERROR_CHECK(esp_event_loop_create_default());
    if (fb_clock_start() != ESP_OK) {
        ESP_LOGW(TAG, "no clock; the age of the numbers will be judged without one");
    }

    // A failure to associate is not fatal: WiFi keeps retrying underneath,
    // and the screen says so in its corner.
    fb_wifi_start();
    ESP_ERROR_CHECK(fb_mqtt_start());
}
