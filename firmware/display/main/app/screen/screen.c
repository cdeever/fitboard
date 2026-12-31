#include "screen.h"

#include "clock.h"
#include "esp_log.h"
#include "freertos/FreeRTOS.h"
#include "freertos/semphr.h"
#include "freertos/task.h"
#include "panel.h"

static const char *TAG = "screen";

static SemaphoreHandle_t lock;
static fb_view_t shown = {.link = FB_LINK_NO_WIFI}; // guarded by lock
static TaskHandle_t task;

static void draw(const fb_view_t *view)
{
    for (int y = 0; y < FB_SCREEN_H; y += FB_BAND_ROWS) {
        fb_draw(view, y, FB_BAND_ROWS, fb_panel_band());
        if (fb_panel_push(y, FB_BAND_ROWS) != ESP_OK) {
            ESP_LOGW(TAG, "a band was not drawn");
        }
    }
}

static fb_view_t snapshot(void)
{
    xSemaphoreTake(lock, portMAX_DELAY);
    fb_view_t view = shown;
    xSemaphoreGive(lock);
    view.now = fb_clock_now();
    return view;
}

static bool is_old(const fb_view_t *view)
{
    return view->has_running && fb_running_is_old(&view->running, view->now);
}

static void screen_task(void *arg)
{
    (void)arg;
    fb_view_t view = snapshot();
    bool old = is_old(&view);
    draw(&view);
    fb_panel_light();

    for (;;) {
        // Woken when something was set; otherwise once a second, to see
        // whether the numbers have become old in the meantime.
        bool changed = ulTaskNotifyTake(pdTRUE, pdMS_TO_TICKS(1000)) != 0;
        view = snapshot();
        if (changed || is_old(&view) != old) {
            old = is_old(&view);
            draw(&view);
        }
    }
}

esp_err_t fb_screen_start(void)
{
    lock = xSemaphoreCreateMutex();
    if (lock == NULL || xTaskCreate(screen_task, "screen", 4096, NULL, 4, &task) != pdPASS) {
        return ESP_ERR_NO_MEM;
    }
    return ESP_OK;
}

void fb_screen_running(const fb_running_t *running)
{
    xSemaphoreTake(lock, portMAX_DELAY);
    shown.running = *running;
    shown.has_running = true;
    xSemaphoreGive(lock);
    xTaskNotifyGive(task);
}

void fb_screen_link(fb_link_t link)
{
    xSemaphoreTake(lock, portMAX_DELAY);
    bool changed = shown.link != link;
    shown.link = link;
    xSemaphoreGive(lock);
    if (changed) {
        xTaskNotifyGive(task);
    }
}
