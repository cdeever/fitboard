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
static TaskHandle_t task;

// All of these are guarded by lock.
static struct {
    bool has_numbers;
    fb_numbers_t numbers;
    fb_months_t months;
} sports[FB_SPORTS];
static fb_link_t link_now = FB_LINK_NO_WIFI;
static fb_awake_t awake;
static fb_sport_t sport; // which is shown
static int back;         // and which month of it: 0 is now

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
    fb_view_t view = {
        .sport = sport,
        .has_numbers = sports[sport].has_numbers,
        .numbers = sports[sport].numbers,
        .link = link_now,
    };
    const fb_months_t *months = &sports[sport].months;
    if (back > months->count) {
        back = months->count;
    }
    if (back > 0) {
        *month = months->months[back - 1];
        view.month = month;
    }
    xSemaphoreGive(lock);
    view.now = fb_clock_now();
    return view;
}

static bool is_old(const fb_view_t *view)
{
    return view->has_numbers && fb_numbers_is_old(&view->numbers, view->now);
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

// move goes where a swipe leads, and says whether that is somewhere else. The
// caller holds the lock.
static bool move(fb_swiped_t swiped)
{
    fb_sport_t was = sport;
    int was_back = back;
    // The finger pulls the screen along: the past is to the left of now, and
    // biking is below running.
    if (swiped == FB_SWIPE_RIGHT && back < sports[sport].months.count) {
        back++;
    } else if (swiped == FB_SWIPE_LEFT && back > 0) {
        back--;
    } else if (swiped == FB_SWIPE_UP && sport + 1 < FB_SPORTS) {
        sport++; // the month stays, to be compared
    } else if (swiped == FB_SWIPE_DOWN && sport > 0) {
        sport--;
    }
    return sport != was || back != was_back;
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
        fb_swiped_t swiped = fb_swipe_reading(&swipe, pressed, x, y, dark, now_ms());
        if (swipe.down && !was_down) {
            ESP_LOGI(TAG, "touch at %d,%d", x, y);
        }

        xSemaphoreTake(lock, portMAX_DELAY);
        fb_awake_touch(&awake, pressed, now_ms());
        bool asleep = fb_awake_tick(&awake, now_ms());
        if (asleep) {
            sport = FB_RUNNING;
            back = 0;
        } else if (move(swiped)) {
            changed = true;
        }
        fb_sport_t at = sport;
        int at_back = back;
        xSemaphoreGive(lock);
        if (swiped != FB_SWIPE_NONE) {
            static const char *const WAYS[] = {"", "left", "right", "up", "down"};
            ESP_LOGI(TAG, "swiped %s: sport %d, %d months back", WAYS[swiped], (int)at, at_back);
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

void fb_screen_numbers(fb_sport_t of, const fb_numbers_t *numbers)
{
    xSemaphoreTake(lock, portMAX_DELAY);
    bool is_new = sports[of].has_numbers && fb_numbers_has_new(&sports[of].numbers, numbers);
    sports[of].numbers = *numbers;
    sports[of].has_numbers = true;
    fb_awake_numbers(&awake, is_new, now_ms());
    if (is_new) {
        sport = of; // it is what there is to see
        back = 0;
    }
    xSemaphoreGive(lock);
    xTaskNotifyGive(task);
}

void fb_screen_months(fb_sport_t of, const fb_months_t *now)
{
    xSemaphoreTake(lock, portMAX_DELAY);
    sports[of].months = *now;
    bool seen = sport == of && back > 0;
    xSemaphoreGive(lock);
    if (seen) {
        xTaskNotifyGive(task);
    }
}

void fb_screen_link(fb_link_t link)
{
    xSemaphoreTake(lock, portMAX_DELAY);
    bool changed = link_now != link;
    link_now = link;
    fb_awake_link(&awake, link == FB_LINK_UP, now_ms());
    xSemaphoreGive(lock);
    if (changed) {
        xTaskNotifyGive(task);
    }
}
