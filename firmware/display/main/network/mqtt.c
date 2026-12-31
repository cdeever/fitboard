// After the cover screen's in github.com/cdeever/eds (ADR-0004), without its
// commands, presence and updates.
#include "mqtt.h"

#include <stdio.h>
#include <string.h>

#include "clock.h"
#include "config.h"
#include "credentials.h"
#include "esp_heap_caps.h"
#include "esp_log.h"
#include "event_log.h"
#include "freertos/FreeRTOS.h"
#include "freertos/task.h"
#include "mqtt_client.h"
#include "running.h"
#include "screen.h"
#include "wifi.h"

static const char *TAG = "mqtt";

static esp_mqtt_client_handle_t client;
static volatile bool connected;

// A message longer than the client's buffer arrives in pieces, and only the
// first says which topic it is on. This remembers.
static enum { NOTHING, RUNNING, MONTHS } keeping;
static char message[FB_MAX_MESSAGE_BYTES];

static void on_connected(void)
{
    ESP_LOGI(TAG, "connected; subscribing to %s and %s", FB_TOPIC_RUNNING, FB_TOPIC_MONTHS);
    esp_mqtt_client_subscribe(client, FB_TOPIC_RUNNING, 1);
    esp_mqtt_client_subscribe(client, FB_TOPIC_MONTHS, 1);

    char extra[64];
    snprintf(extra, sizeof(extra), "\"ip\":\"%s\",\"rssi\":%d", fb_wifi_ip(), fb_wifi_rssi());
    fb_event_log_with(FB_EVENT_INFO, "mqtt.connected", extra, "Connected to the broker");
    connected = true;
    fb_screen_link(FB_LINK_UP);
}

static void rejected(size_t bytes, const char *why)
{
    // The display keeps its last numbers, which looks like nothing having
    // been sent. So it is said here.
    char extra[32];
    snprintf(extra, sizeof(extra), "\"bytes\":%u", (unsigned)bytes);
    ESP_LOGW(TAG, "ignored a message of %u bytes: %s", (unsigned)bytes, why);
    fb_event_log_with(FB_EVENT_WARN, "running.rejected", extra, "Ignored a message: %s", why);
}

static void on_running(size_t len)
{
    fb_running_t running;
    if (!fb_running_parse(message, len, &running)) {
        rejected(len, "it is not one this firmware reads");
        return;
    }
    ESP_LOGI(TAG, "numbers for %04d-%02d-%02d", running.date.year, running.date.month, running.date.day);
    fb_screen_running(&running);
}

static void on_months(size_t len)
{
    static fb_months_t months; // too large for this task's stack
    if (!fb_months_parse(message, len, &months)) {
        rejected(len, "they are not months this firmware reads");
        return;
    }
    ESP_LOGI(TAG, "%d months gone by", months.count);
    fb_screen_months(&months);
}

static bool topic_is(const esp_mqtt_event_handle_t event, const char *topic)
{
    return event->topic_len == (int)strlen(topic) && memcmp(event->topic, topic, (size_t)event->topic_len) == 0;
}

static void on_data(const esp_mqtt_event_handle_t event)
{
    size_t offset = (size_t)event->current_data_offset;
    size_t len = (size_t)event->data_len;
    size_t total = (size_t)event->total_data_len;

    if (offset == 0) {
        keeping = topic_is(event, FB_TOPIC_RUNNING) ? RUNNING : topic_is(event, FB_TOPIC_MONTHS) ? MONTHS : NOTHING;
        if (keeping != NOTHING && total > sizeof(message)) {
            keeping = NOTHING;
            rejected(total, "it is too large");
        }
    }
    if (keeping == NOTHING || offset + len > sizeof(message)) {
        return;
    }
    memcpy(message + offset, event->data, len);
    if (offset + len >= total) {
        if (keeping == RUNNING) {
            on_running(total);
        } else {
            on_months(total);
        }
        keeping = NOTHING;
    }
}

static void on_mqtt_event(void *arg, esp_event_base_t base, int32_t id, void *data)
{
    (void)arg;
    (void)base;
    const esp_mqtt_event_handle_t event = (esp_mqtt_event_handle_t)data;

    switch ((esp_mqtt_event_id_t)id) {
    case MQTT_EVENT_CONNECTED:
        on_connected();
        break;
    case MQTT_EVENT_DATA:
        on_data(event);
        break;
    case MQTT_EVENT_DISCONNECTED:
        keeping = NOTHING;
        fb_screen_link(fb_wifi_connected() ? FB_LINK_NO_BROKER : FB_LINK_NO_WIFI);
        // This fires for every failed attempt as well as for a lost
        // connection. Only the loss is an event.
        if (connected) {
            connected = false;
            ESP_LOGW(TAG, "disconnected; the client will keep retrying");
            fb_event_log(FB_EVENT_WARN, "mqtt.disconnected", "Lost the broker");
        }
        break;
    case MQTT_EVENT_ERROR:
        if (event->error_handle->error_type == MQTT_ERROR_TYPE_SUBSCRIBE_FAILED) {
            fb_event_log(FB_EVENT_ERROR, "mqtt.refused", "The broker refused the subscription");
            ESP_LOGE(TAG, "the broker refused a subscription");
        } else if (event->error_handle->error_type == MQTT_ERROR_TYPE_CONNECTION_REFUSED) {
            ESP_LOGE(TAG, "the broker refused the connection (code %d)",
                     event->error_handle->connect_return_code);
        } else {
            ESP_LOGE(TAG, "transport error: esp_err 0x%x, tls 0x%x, errno %d (heap free %u, largest %u)",
                     (unsigned)event->error_handle->esp_tls_last_esp_err,
                     (unsigned)event->error_handle->esp_tls_stack_err,
                     event->error_handle->esp_transport_sock_errno,
                     (unsigned)heap_caps_get_free_size(MALLOC_CAP_DEFAULT),
                     (unsigned)heap_caps_get_largest_free_block(MALLOC_CAP_DEFAULT));
        }
        break;
    default:
        break;
    }
}

static void log_health(void)
{
    char extra[128];
    snprintf(extra, sizeof(extra), "\"rssi\":%d,\"heap_free\":%u,\"heap_min\":%u,\"clock\":%s",
             fb_wifi_rssi(),
             (unsigned)heap_caps_get_free_size(MALLOC_CAP_DEFAULT),
             (unsigned)heap_caps_get_minimum_free_size(MALLOC_CAP_DEFAULT),
             fb_clock_now() != 0 ? "true" : "false");
    fb_event_log_with(FB_EVENT_INFO, "display.health", extra, "Health report");
}

// log_task carries queued events to the display's log topic, only while the
// broker is there, so events recorded offline wait in their queue. It is also
// what notices WiFi going: the client says only that it lost the broker.
static void log_task(void *arg)
{
    (void)arg;
    static char line[FB_EVENT_LINE_LEN];
    TickType_t last_health = xTaskGetTickCount();
    bool clock_known = false;

    for (;;) {
        if (!clock_known && fb_clock_now() != 0) {
            clock_known = true;
            ESP_LOGI(TAG, "a time server answered");
            fb_event_log(FB_EVENT_INFO, "clock.set", "A time server answered");
        }
        if (!connected) {
            fb_screen_link(fb_wifi_connected() ? FB_LINK_NO_BROKER : FB_LINK_NO_WIFI);
            vTaskDelay(pdMS_TO_TICKS(250));
            continue;
        }
        if (xTaskGetTickCount() - last_health >= pdMS_TO_TICKS(FB_HEALTH_INTERVAL_MS)) {
            last_health = xTaskGetTickCount();
            log_health();
        }
        if (!fb_event_log_receive(line, sizeof(line), pdMS_TO_TICKS(250))) {
            continue;
        }
        // QoS 1 and not retained: each event should arrive once.
        if (esp_mqtt_client_publish(client, FB_TOPIC_LOG, line, 0, 1, 0) < 0) {
            ESP_LOGW(TAG, "could not publish an event: %s", line);
        }
    }
}

esp_err_t fb_mqtt_start(void)
{
    esp_mqtt_client_config_t config = {
        .broker.address.uri = fb_cred_mqtt_uri(),
        // With no CA provisioned the handshake fails, which is the right
        // answer to "who am I talking to?".
        .broker.verification.certificate = fb_cred_mqtt_ca(),
        .credentials = {
            .username = fb_cred_mqtt_username(),
            // The account's name, `<tenant>-<device>`: one of a kind here.
            .client_id = fb_cred_mqtt_username(),
            .authentication.password = fb_cred_mqtt_password(),
        },
        // How long a broker that went quietly goes unnoticed, about.
        .session.keepalive = 30,
        .network.reconnect_timeout_ms = 5000,
    };
    client = esp_mqtt_client_init(&config);
    if (client == NULL) {
        return ESP_FAIL;
    }
    ESP_ERROR_CHECK(esp_mqtt_client_register_event(client, ESP_EVENT_ANY_ID, &on_mqtt_event, NULL));
    if (xTaskCreate(log_task, "events", 4096, NULL, 3, NULL) != pdPASS) {
        return ESP_ERR_NO_MEM;
    }
    ESP_LOGI(TAG, "dialing %s as %s", fb_cred_mqtt_uri(), fb_cred_mqtt_username());
    return esp_mqtt_client_start(client);
}
