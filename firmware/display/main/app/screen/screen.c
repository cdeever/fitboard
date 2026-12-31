#include "screen.h"

#include "awake.h"
#include "clock.h"
#include "config.h"
#include "esp_log.h"
#include "esp_timer.h"
#include "event_log.h"
#include "freertos/FreeRTOS.h"
#include "freertos/semphr.h"
#include "freertos/task.h"
#include "panel.h"
#include "swipe.h"
#include "touch.h"
#include "touch_map.h"

static const char *TAG = "screen";

static SemaphoreHandle_t lock;
static fb_view_t shown = {.link = FB_LINK_NO_WIFI}; // guarded by lock
static fb_awake_t awake;                            // guarded by lock
static fb_months_t months;                          // guarded by lock
static int back;                                    // months; 0 is now. Guarded by lock
static TaskHandle_t task;

static int64_t now_ms(void)
{
    return esp_timer_get_time() / 1000;
}

static void draw(const fb_view_t *view)
{
    for (int y = 0; y < FB_SCREEN_H; y += FB_BAND_ROWS) {
        fb_draw(view, y, FB_BAND_ROWS, fb_panel_band());
        if (fb_panel_push(y, FB_BAND_ROWS) != ESP_OK) {
            ESP_LOGW(TAG, "a band was not drawn");
        }
    }
}

// month is a copy for the view to point to, so that drawing needs no lock.
static fb_view_t snapshot(fb_month_t *month)
{
    xSemaphoreTake(lock, portMAX_DELAY);
    fb_view_t view = shown;
    if (back > months.count) {
        back = months.count;
    }
    if (back > 0) {
        *month = months.months[back - 1];
        view.month = month;
    }
    xSemaphoreGive(lock);
    view.now = fb_clock_now();
    return view;
}

static bool is_old(const fb_view_t *view)
{
    return view->has_running && fb_running_is_old(&view->running, view->now);
}

// read_touch says whether the panel is pressed, and where.
static bool read_touch(int *x, int *y)
{
    static const fb_touch_cal_t calibration = {
        .x_min = CONFIG_FB_TOUCH_X_MIN,
        .x_max = CONFIG_FB_TOUCH_X_MAX,
        .y_min = CONFIG_FB_TOUCH_Y_MIN,
        .y_max = CONFIG_FB_TOUCH_Y_MAX,
#if CONFIG_FB_TOUCH_SWAP_XY
        .swap_xy = true,
#endif
#if CONFIG_FB_TOUCH_INVERT_X
        .invert_x = true,
#endif
#if CONFIG_FB_TOUCH_INVERT_Y
        .invert_y = true,
#endif
    };
    int raw_x, raw_y;
    if (!fb_touch_read(&raw_x, &raw_y)) {
        return false;
    }
    fb_touch_map(&calibration, raw_x, raw_y, x, y);
#if CONFIG_FB_PANEL_ROTATE_180
    *x = FB_SCREEN_W - 1 - *x;
    *y = FB_SCREEN_H - 1 - *y;
#endif
    return true;
}

static void screen_task(void *arg)
{
    (void)arg;
    fb_month_t month;
    fb_view_t view = snapshot(&month);
    fb_swipe_t swipe = {0};
    bool old = is_old(&view);
    bool dark = false;
    draw(&view);
    fb_panel_light();

    for (;;) {
        // Woken when something was set; otherwise in time to ask the touch
        // panel again.
        bool changed = ulTaskNotifyTake(pdTRUE, pdMS_TO_TICKS(FB_TOUCH_POLL_MS)) != 0;
        int x = 0, y = 0;
        bool pressed = read_touch(&x, &y);
        bool was_down = swipe.down;
        int swiped = fb_swipe_reading(&swipe, pressed, x, y, dark, now_ms());
        if (swipe.down && !was_down) {
            ESP_LOGI(TAG, "touch at %d,%d", x, y);
        }

        xSemaphoreTake(lock, portMAX_DELAY);
        fb_awake_touch(&awake, pressed, now_ms());
        bool asleep = fb_awake_tick(&awake, now_ms());
        int want = asleep ? 0 : back - swiped; // left is back in time
        if (want >= 0 && want <= months.count && want != back) {
            back = want;
            changed = true;
        }
        int at = back;
        xSemaphoreGive(lock);
        if (swiped != 0) {
            ESP_LOGI(TAG, "swiped %s: %d months back", swiped < 0 ? "left" : "right", at);
        }

        if (asleep) {
            if (!dark) {
                dark = true;
                fb_panel_sleep();
                ESP_LOGI(TAG, "asleep");
                fb_event_log(FB_EVENT_INFO, "screen.asleep", "Asleep");
            }
            continue; // what changes meanwhile is drawn on waking
        }

        view = snapshot(&month);
        if (dark) {
            // The picture before the light.
            fb_panel_wake();
        }
        if (dark || changed || is_old(&view) != old) {
            old = is_old(&view);
            draw(&view);
        }
        if (dark) {
            dark = false;
            fb_panel_light();
            ESP_LOGI(TAG, "awake%s", pressed ? ", by a touch" : "");
            fb_event_log(FB_EVENT_INFO, "screen.awake", "Awake%s", pressed ? ", by a touch" : "");
        }
    }
}

esp_err_t fb_screen_start(void)
{
    fb_awake_init(&awake, (int64_t)CONFIG_FB_SLEEP_MINUTES * 60 * 1000, now_ms());
    lock = xSemaphoreCreateMutex();
    if (lock == NULL || xTaskCreate(screen_task, "screen", 6144, NULL, 4, &task) != pdPASS) {
        return ESP_ERR_NO_MEM;
    }
    return ESP_OK;
}

void fb_screen_running(const fb_running_t *running)
{
    xSemaphoreTake(lock, portMAX_DELAY);
    bool new_run = shown.has_running && fb_running_has_new_run(&shown.running, running);
    shown.running = *running;
    shown.has_running = true;
    fb_awake_numbers(&awake, new_run, now_ms());
    if (new_run) {
        back = 0; // it is what there is to see
    }
    xSemaphoreGive(lock);
    xTaskNotifyGive(task);
}

void fb_screen_months(const fb_months_t *now)
{
    xSemaphoreTake(lock, portMAX_DELAY);
    months = *now;
    bool seen = back > 0;
    xSemaphoreGive(lock);
    if (seen) {
        xTaskNotifyGive(task);
    }
}

void fb_screen_link(fb_link_t link)
{
    xSemaphoreTake(lock, portMAX_DELAY);
    bool changed = shown.link != link;
    shown.link = link;
    fb_awake_link(&awake, link == FB_LINK_UP, now_ms());
    xSemaphoreGive(lock);
    if (changed) {
        xTaskNotifyGive(task);
    }
}
