// Host tests for what the display reads and draws. With --pictures DIR it
// saves the screens as BMP files instead.
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "awake.h"
#include "cJSON.h"
#include "draw.h"
#include "event_format.h"
#include "numbers.h"
#include "swipe.h"
#include "touch_map.h"

static int checks, failures;

#define CHECK(what)                                              \
    do {                                                         \
        checks++;                                                \
        if (!(what)) {                                           \
            failures++;                                          \
            printf("%s:%d: %s\n", __FILE__, __LINE__, #what);    \
        }                                                        \
    } while (0)

static void check_text(int line, const char *got, const char *want)
{
    checks++;
    if (strcmp(got, want) != 0) {
        failures++;
        printf("%s:%d: got \"%s\", want \"%s\"\n", __FILE__, line, got, want);
    }
}

// The example in ADR-0003.
#define EXAMPLE                                                                         \
    "{\"date\":\"2027-01-09\",\"miles\":{\"day\":3.11,\"week\":12.4,\"month\":21.75,"   \
    "\"year\":21.75},\"days_since\":0,\"streak\":5,\"read\":\"2027-01-09T08:45:12-05:00\"}"
#define EXAMPLE_READ 1799502312LL

static bool parse(const char *json, fb_numbers_t *r)
{
    return fb_numbers_parse(json, strlen(json), r);
}

// parse_with reads the example with one piece of it changed.
static bool parse_with(const char *from, const char *to, fb_numbers_t *r)
{
    char json[512];
    const char *at = strstr(EXAMPLE, from);
    if (at == NULL) {
        printf("the example has no %s\n", from);
        exit(2);
    }
    snprintf(json, sizeof(json), "%.*s%s%s", (int)(at - EXAMPLE), EXAMPLE, to, at + strlen(from));
    return parse(json, r);
}

static void test_parse(void)
{
    fb_numbers_t r = {0};
    CHECK(parse(EXAMPLE, &r));
    CHECK(r.date.year == 2027 && r.date.month == 1 && r.date.day == 9);
    CHECK(r.day_mi == 3.11f && r.week_mi == 12.4f && r.month_mi == 21.75f && r.year_mi == 21.75f);
    CHECK(r.ever && r.days_since == 0 && r.streak == 5);
    CHECK(r.read == EXAMPLE_READ && r.read_offset == -5 * 3600);

    CHECK(parse_with("\"days_since\":0", "\"days_since\":null", &r) && !r.ever);
    CHECK(parse_with("\"streak\"", "\"goal\":[1],\"streak\"", &r)); // one it does not know
    CHECK(parse_with("08:45:12-05:00", "13:45:12Z", &r) && r.read == EXAMPLE_READ && r.read_offset == 0);
    CHECK(parse_with("08:45:12-05:00", "19:15:12+05:30", &r) && r.read == EXAMPLE_READ);
    CHECK(parse_with("2027-01-09\",", "2028-02-29\",", &r));

    // What is not whole is refused, and changes nothing.
    static const char *const bad[][2] = {
        {"\"days_since\":0,", ""}, {"\"days_since\":0", "\"days_since\":-1"},
        {"\"days_since\":0", "\"days_since\":1.5"}, {"\"day\":3.11,", ""},
        {"\"day\":3.11", "\"day\":\"3.11\""}, {"\"day\":3.11", "\"day\":-1"},
        {"\"day\":3.11", "\"day\":1e30"}, {"\"streak\":5,", ""},
        {"2027-01-09\",", "2027-02-29\","}, {"2027-01-09\",", "2027-1-9\","},
        {"2027-01-09\",", "2027-01-09x\","}, {"-05:00", ""}, {"-05:00", "-0500"},
        {"-05:00", "-05:00x"}, {"08:45:12", "25:45:12"}, {"\"miles\":{", "\"miles\":3,\"x\":{"},
    };
    for (size_t i = 0; i < sizeof(bad) / sizeof(bad[0]); i++) {
        fb_numbers_t kept = {.streak = 77};
        checks++;
        if (parse_with(bad[i][0], bad[i][1], &kept) || kept.streak != 77) {
            failures++;
            printf("accepted, or changed something: %s -> %s\n", bad[i][0], bad[i][1]);
        }
    }
    // Cut short anywhere, and with no terminator to run to.
    for (size_t n = 0; n < strlen(EXAMPLE); n++) {
        char *cut = malloc(n + 1);
        memcpy(cut, EXAMPLE, n);
        CHECK(!fb_numbers_parse(cut, n, &r));
        free(cut);
    }
}

static void test_old(void)
{
    fb_numbers_t r;
    CHECK(parse(EXAMPLE, &r));
    CHECK(!fb_numbers_is_old(&r, EXAMPLE_READ));
    CHECK(!fb_numbers_is_old(&r, EXAMPLE_READ + 3600));
    CHECK(fb_numbers_is_old(&r, EXAMPLE_READ + 3601));
    CHECK(!fb_numbers_is_old(&r, 0)); // read during its day: all that can be said

    // Read at 23:50 and still for that day: old a minute after midnight,
    // though it was read ten minutes ago.
    CHECK(parse_with("T08:45:12", "T23:50:00", &r));
    CHECK(!fb_numbers_is_old(&r, r.read + 600 + 59));
    CHECK(fb_numbers_is_old(&r, r.read + 600 + 60));

    // Midnight's own message: for the new day, last read ten minutes before.
    CHECK(parse_with("2027-01-09T08:45:12", "2027-01-08T23:50:00", &r));
    CHECK(!fb_numbers_is_old(&r, 0));
    CHECK(!fb_numbers_is_old(&r, r.read + 600));

    // Garmin out of reach since the afternoon: old even with no clock.
    CHECK(parse_with("2027-01-09T08:45:12", "2027-01-08T15:00:00", &r));
    CHECK(fb_numbers_is_old(&r, 0));
}

static void test_words(void)
{
    static const struct {
        float miles;
        const char *want;
    } miles[] = {{0, "0.0"}, {3.11f, "3.1"}, {8.25f, "8.3"}, {99.94f, "99.9"}, {99.96f, "100"},
                 {315.5f, "316"}, {999.6f, "1,000"}, {1234.5f, "1,235"}, {99999, "99,999"}};
    char s[48];
    for (size_t i = 0; i < sizeof(miles) / sizeof(miles[0]); i++) {
        fb_format_miles(s, sizeof(s), miles[i].miles);
        check_text(__LINE__, s, miles[i].want);
    }

    fb_numbers_t r;
    CHECK(parse(EXAMPLE, &r));
    fb_format_as_of(s, sizeof(s), &r);
    check_text(__LINE__, s, "as of 1/9 08:45");
    CHECK(parse_with("T08:45:12", "T00:05:00", &r));
    fb_format_as_of(s, sizeof(s), &r);
    check_text(__LINE__, s, "as of 1/9 00:05");
    CHECK(parse_with("2027-01-09T08:45:12", "2026-12-31T12:00:00", &r));
    fb_format_as_of(s, sizeof(s), &r);
    check_text(__LINE__, s, "as of 12/31 12:00");
}

static uint16_t frame[FB_SCREEN_W * FB_SCREEN_H];

static void draw_frame(const fb_view_t *view)
{
    for (int y = 0; y < FB_SCREEN_H; y += FB_BAND_ROWS) {
        fb_draw(view, y, FB_BAND_ROWS, frame + y * FB_SCREEN_W);
    }
}

// lit says whether anything but the ground is in a box of the screen.
static bool lit(int x0, int y0, int x1, int y1)
{
    for (int y = y0; y < y1; y++) {
        for (int x = x0; x < x1; x++) {
            if (frame[y * FB_SCREEN_W + x] != frame[0]) {
                return true;
            }
        }
    }
    return false;
}

static void test_draw(void)
{
    fb_view_t v = {.has_numbers = true};
    CHECK(parse(EXAMPLE, &v.numbers));

    // The bands join up: the same screen, whatever they are cut into.
    static uint16_t whole[FB_SCREEN_W * FB_SCREEN_H];
    fb_draw(&v, 0, FB_SCREEN_H, whole);
    draw_frame(&v);
    CHECK(memcmp(whole, frame, sizeof(frame)) == 0);

    // The widest there can be, and nothing runs into anything else.
    v.numbers.day_mi = v.numbers.week_mi = v.numbers.month_mi = v.numbers.year_mi = 88888;
    v.numbers.streak = 88888;
    v.link = FB_LINK_NO_BROKER;
    v.now = v.numbers.read + 90 * 86400;
    static const int since[] = {8, 88, 888, 8888, 88888};
    for (size_t i = 0; i < sizeof(since) / sizeof(since[0]); i++) {
        v.numbers.days_since = since[i];
        draw_frame(&v);
        CHECK(lit(20, 60, 130, 150));
        CHECK(!lit(0, 0, 8, FB_SCREEN_H) && !lit(FB_SCREEN_W - 8, 0, FB_SCREEN_W, FB_SCREEN_H)); // sides
        CHECK(!lit(138, 42, 150, 204)); // between the days and the miles
        CHECK(!lit(0, 154, 156, 160));  // between the number and its words
        CHECK(!lit(0, 0, FB_SCREEN_W, 8) && !lit(0, 233, FB_SCREEN_W, FB_SCREEN_H));
    }
    // The longest foot, and the longest mark beside it.
    CHECK(parse_with("2027-01-09T08:45:12", "2026-11-28T10:58:00", &v.numbers));
    char s[48];
    fb_format_as_of(s, sizeof(s), &v.numbers);
    CHECK(14 + fb_text_width(&fb_font_text, s) + 10 < FB_SCREEN_W - 30 - fb_text_width(&fb_font_text, "no broker"));
    // A label and the widest miles beside it, with room between: the most
    // anyone runs in a month, and in a year.
    int miles_right = FB_SCREEN_W - 14 - 22;
    CHECK(152 + fb_text_width(&fb_font_text, "MONTH") + 12 <= miles_right - fb_text_width(&fb_font_number, "88.8"));
    CHECK(152 + fb_text_width(&fb_font_text, "MONTH") + 12 <= miles_right - fb_text_width(&fb_font_number, "888"));
    CHECK(152 + fb_text_width(&fb_font_text, "YEAR") + 4 <= miles_right - fb_text_width(&fb_font_number, "8,888"));

    // With the link up, no mark; before a message, no numbers.
    v = (fb_view_t){.link = FB_LINK_UP};
    draw_frame(&v);
    CHECK(!lit(0, 208, FB_SCREEN_W, FB_SCREEN_H));
    CHECK(!lit(0, 42, FB_SCREEN_W, 108));
}

static void test_events(void)
{
    char line[FB_EVENT_LINE_LEN];
    CHECK(fb_event_format(line, sizeof(line), FB_EVENT_WARN, "numbers.rejected", "a \"quoted\"\n reason", 5, 2,
                          "\"bytes\":9") == strlen(line));
    check_text(__LINE__, line,
               "{\"level\":\"warn\",\"event\":\"numbers.rejected\",\"msg\":\"a \\\"quoted\\\"\\u000a reason\","
               "\"uptime_ms\":5,\"dropped\":2,\"bytes\":9}");
    CHECK(fb_event_format(line, 16, FB_EVENT_INFO, "system.boot", "Started", 0, 0, NULL) == 0);

    // However long the message, the line is whole JSON.
    char longest[600];
    memset(longest, '"', sizeof(longest) - 1);
    longest[sizeof(longest) - 1] = '\0';
    CHECK(fb_event_format(line, sizeof(line), FB_EVENT_INFO, "e", longest, 0, 0, NULL) > 0);
    cJSON *json = cJSON_Parse(line);
    CHECK(json != NULL);
    cJSON_Delete(json);
}

static void test_new_run(void)
{
    fb_numbers_t before, now;
    CHECK(parse_with("\"days_since\":0", "\"days_since\":3", &before));
    now = before;
    CHECK(!fb_numbers_has_new(&before, &now)); // the same again
    now.days_since = 0, now.year_mi += 3.1f;
    CHECK(fb_numbers_has_new(&before, &now));
    now = before, now.days_since = 0; // on a treadmill that gave no distance
    CHECK(fb_numbers_has_new(&before, &now));
    now = before, now.days_since = 1; // yesterday's, from a watch that synced late
    CHECK(fb_numbers_has_new(&before, &now));

    // The second in a day.
    CHECK(parse(EXAMPLE, &before));
    now = before, now.day_mi += 2, now.year_mi += 2;
    CHECK(fb_numbers_has_new(&before, &now));

    // Midnight, and the year's.
    now = before, now.days_since = 1, now.day_mi = 0, now.date.day++;
    CHECK(!fb_numbers_has_new(&before, &now));
    now.date.year++, now.year_mi = 0;
    CHECK(!fb_numbers_has_new(&before, &now));
    // One taken away in Garmin Connect.
    now = before, now.days_since = 4, now.year_mi -= 3;
    CHECK(!fb_numbers_has_new(&before, &now));

    now = before, before.ever = false, before.year_mi = 0;
    CHECK(fb_numbers_has_new(&before, &now)); // the first ever
    CHECK(!fb_numbers_has_new(&before, &before));
}

static void test_awake(void)
{
    const int64_t five = 5 * 60 * 1000;
    fb_awake_t a;
    int64_t t = 1000;
    fb_awake_init(&a, five, t);
    CHECK(!fb_awake_tick(&a, t));
    fb_awake_link(&a, true, t);
    CHECK(!fb_awake_tick(&a, t += 10 * five)); // no numbers yet
    fb_awake_numbers(&a, false, t);
    CHECK(!fb_awake_tick(&a, t + five - 1));
    CHECK(fb_awake_tick(&a, t += five));

    // Numbers without a new run, as at midnight, leave it dark.
    fb_awake_numbers(&a, false, t);
    CHECK(fb_awake_tick(&a, t));

    // One reading is noise; two in a row are a finger.
    fb_awake_touch(&a, true, t);
    fb_awake_touch(&a, false, t += 20);
    fb_awake_touch(&a, true, t += 20);
    CHECK(fb_awake_tick(&a, t));
    fb_awake_touch(&a, true, t += 20);
    CHECK(!fb_awake_tick(&a, t));
    fb_awake_touch(&a, false, t);
    CHECK(!fb_awake_tick(&a, t + five - 1));
    // A touch on a lit screen starts the wait again.
    t += five - 1000;
    fb_awake_touch(&a, true, t);
    fb_awake_touch(&a, true, t);
    fb_awake_touch(&a, false, t);
    CHECK(!fb_awake_tick(&a, t + five - 1));
    CHECK(fb_awake_tick(&a, t += five));

    fb_awake_numbers(&a, true, t);
    CHECK(!fb_awake_tick(&a, t));
    CHECK(fb_awake_tick(&a, t += five));

    // A moment without the broker does not light it, however often it is
    // told. A minute does, and it stays lit until five minutes after.
    fb_awake_link(&a, false, t);
    CHECK(fb_awake_tick(&a, t += FB_LOST_FOR_MS - 1));
    fb_awake_link(&a, true, t);
    CHECK(fb_awake_tick(&a, t += FB_LOST_FOR_MS));
    fb_awake_link(&a, false, t);
    fb_awake_link(&a, false, t += FB_LOST_FOR_MS / 2);
    CHECK(fb_awake_tick(&a, t));
    fb_awake_link(&a, false, t += FB_LOST_FOR_MS / 2);
    CHECK(!fb_awake_tick(&a, t));
    CHECK(!fb_awake_tick(&a, t += 10 * five));
    fb_awake_link(&a, true, t);
    CHECK(!fb_awake_tick(&a, t + five - 1));
    CHECK(fb_awake_tick(&a, t + five));
}

#define MONTH_JSON "{\"month\":\"2026-11\",\"miles\":42.7,\"runs\":9,\"longest\":8.1,\"active\":17,\"year\":296.31}"

static bool parse_months(const char *list, fb_months_t *m)
{
    static char json[8192];
    snprintf(json, sizeof(json), "{\"months\":%s}", list);
    return fb_months_parse(json, strlen(json), m);
}

static void test_months(void)
{
    static fb_months_t m;
    CHECK(parse_months("[" MONTH_JSON "]", &m) && m.count == 1);
    const fb_month_t *n = &m.months[0];
    CHECK(n->year == 2026 && n->month == 11 && n->miles == 42.7f && n->count == 9);
    CHECK(n->longest_mi == 8.1f && n->active == 17 && n->year_mi == 296.31f);
    CHECK(parse_months("[]", &m) && m.count == 0);

    // Thirty: the first twenty-four are kept.
    static char list[8000] = "[" MONTH_JSON;
    for (int i = 1; i < 30; i++) {
        strcat(list, "," MONTH_JSON);
    }
    strcat(list, "]");
    CHECK(parse_months(list, &m) && m.count == FB_MONTHS_MAX);

    // Biking's say rides.
    CHECK(parse_months("[{\"month\":\"2026-11\",\"miles\":118.4,\"rides\":6,\"longest\":31.5,\"active\":17,\"year\":1362}]", &m));
    CHECK(m.months[0].count == 6);

    // One bad month refuses them all, and what was there stays.
    m.count = 7;
    CHECK(!parse_months("[" MONTH_JSON ",{\"month\":\"2026-10\"}]", &m) && m.count == 7);
    CHECK(!parse_months("[" MONTH_JSON ",{\"month\":\"2026-13\",\"miles\":1,\"runs\":1,\"longest\":1,\"active\":1,\"year\":1}]", &m));
    CHECK(!parse_months("[3]", &m) && !parse_months("{}", &m) && !parse_months("null", &m) && m.count == 7);
    CHECK(!fb_months_parse("", 0, &m));

    // Drawn at its widest, nothing runs into anything else.
    fb_month_t widest = {2026, 11, 888, 88.8f, 8888, 88, 30};
    fb_view_t v = {.has_numbers = true, .month = &widest, .link = FB_LINK_NO_BROKER};
    CHECK(parse(EXAMPLE, &v.numbers));
    static const float miles[] = {8.8f, 88.8f, 888, 8888};
    for (size_t i = 0; i < sizeof(miles) / sizeof(miles[0]); i++) {
        widest.miles = miles[i];
        draw_frame(&v);
        CHECK(lit(20, 70, 130, 140));
        CHECK(!lit(0, 0, 8, FB_SCREEN_H) && !lit(138, 42, 150, 204) && !lit(FB_SCREEN_W - 8, 0, FB_SCREEN_W, FB_SCREEN_H));
    }
    // Biking is told from running by more than its words.
    static uint16_t running[FB_SCREEN_W * FB_SCREEN_H];
    memcpy(running, frame, sizeof(running));
    v.sport = FB_BIKING;
    draw_frame(&v);
    CHECK(memcmp(running, frame, sizeof(running)) != 0);
    CHECK(!lit(138, 42, 150, 204));
    int right = FB_SCREEN_W - 14;
    int text_mi = 152 + fb_text_width(&fb_font_text, "LONG");
    CHECK(text_mi + 4 <= right - 22 - fb_text_width(&fb_font_number, "26.2"));
    int days = 152 + fb_text_width(&fb_font_text, "ACTIVE");
    CHECK(days + 8 <= right - 4 - fb_text_width(&fb_font_text, "days") - fb_text_width(&fb_font_number, "31"));
}

// drag moves a finger from one place to another in steps of 20 ms, and
// returns the swipe in it. every: only each such reading is
// felt, as when a finger moves fast.
static fb_swiped_t drag(fb_swipe_t *s, int x0, int y0, int x1, int y1, int ms, int every, bool dark, int64_t *t)
{
    fb_swiped_t swiped = FB_SWIPE_NONE;
    int steps = ms / 20;
    for (int i = 0; i <= steps; i++, *t += 20) {
        fb_swiped_t now = fb_swipe_reading(s, i % every == 0, x0 + (x1 - x0) * i / steps, y0 + (y1 - y0) * i / steps, dark, *t);
        CHECK(now == FB_SWIPE_NONE || swiped == FB_SWIPE_NONE); // one for each touch
        swiped = now != FB_SWIPE_NONE ? now : swiped;
    }
    return swiped;
}

static void lift(fb_swipe_t *s, int64_t *t)
{
    for (int i = 0; i < 10; i++, *t += 20) {
        CHECK(fb_swipe_reading(s, false, 0, 0, false, *t) == 0);
    }
}

static void test_swipe(void)
{
    fb_swipe_t s = {0};
    int64_t t = 5000;
    CHECK(drag(&s, 250, 120, 80, 130, 300, 1, false, &t) == FB_SWIPE_LEFT); // one, however far
    lift(&s, &t);
    CHECK(drag(&s, 80, 120, 250, 110, 300, 1, false, &t) == FB_SWIPE_RIGHT);
    lift(&s, &t);
    CHECK(drag(&s, 250, 120, 80, 120, 160, 4, false, &t) == FB_SWIPE_LEFT); // losing contact on the way
    lift(&s, &t);
    CHECK(drag(&s, 160, 120, 165, 118, 200, 1, false, &t) == FB_SWIPE_NONE); // a tap
    lift(&s, &t);
    CHECK(drag(&s, 160, 40, 150, 200, 300, 1, false, &t) == FB_SWIPE_DOWN);
    lift(&s, &t);
    CHECK(drag(&s, 160, 200, 175, 40, 300, 1, false, &t) == FB_SWIPE_UP);
    lift(&s, &t);
    CHECK(drag(&s, 100, 40, 260, 200, 300, 1, false, &t) == FB_SWIPE_NONE); // neither
    lift(&s, &t);
    CHECK(drag(&s, 250, 120, 80, 120, 4000, 1, false, &t) == FB_SWIPE_NONE); // resting and drifting
    lift(&s, &t);
    // The touch that wakes it, still moving once it is lit.
    CHECK(drag(&s, 280, 120, 260, 120, 60, 1, true, &t) == FB_SWIPE_NONE);
    CHECK(drag(&s, 260, 120, 80, 120, 200, 1, false, &t) == FB_SWIPE_NONE);
    lift(&s, &t);
    CHECK(drag(&s, 250, 120, 80, 120, 200, 1, false, &t) == FB_SWIPE_LEFT);
}

static void test_touch_map(void)
{
    // The board's own calibration: across is the second reading, backwards.
    const fb_touch_cal_t cal = {240, 3800, 200, 3700, true, true, true};
    int x, y;
    fb_touch_map(&cal, 200, 240, &x, &y);
    CHECK(x == FB_SCREEN_W - 1 && y == FB_SCREEN_H - 1);
    fb_touch_map(&cal, 4095, 4095, &x, &y);
    CHECK(x == 0 && y == 0);
}

static void test_race(void)
{
    fb_view_t v = {.has_numbers = true, .link = FB_LINK_UP};
    CHECK(parse(EXAMPLE, &v.numbers));
    check_text(__LINE__, v.numbers.race, "");
    draw_frame(&v);
    CHECK(!lit(170, 210, FB_SCREEN_W, FB_SCREEN_H));

#define WITH_RACE(name) parse_with("\"streak\"", "\"race\":" name ",\"streak\"", &v.numbers)
    CHECK(WITH_RACE("\"Harvest Moon 5K\""));
    check_text(__LINE__, v.numbers.race, "Harvest Moon 5K");
    draw_frame(&v);
    CHECK(lit(170, 210, FB_SCREEN_W - 14, 232) && !lit(FB_SCREEN_W - 12, 210, FB_SCREEN_W, FB_SCREEN_H));
    // Trouble with the link takes its place.
    static uint16_t without[FB_SCREEN_W * FB_SCREEN_H];
    fb_view_t down = v;
    down.link = FB_LINK_NO_BROKER;
    draw_frame(&down);
    memcpy(without, frame, sizeof(without));
    down.numbers.race[0] = '\0';
    draw_frame(&down);
    CHECK(memcmp(without, frame, sizeof(without)) == 0);

    // However long, it stops short of the longest "as of".
    CHECK(WITH_RACE("\"WWWWWWWWWW WWWWWWWWWW WWWWWWWWWW WWWWWWWWWW WWWWWWWWWW WWWWWWWWWW WWWWWWWWWW\""));
    CHECK(strlen(v.numbers.race) == sizeof(v.numbers.race) - 1);
    v.numbers.read = 1795881480; // 11/28 in the morning
    draw_frame(&v);
    char s[48];
    fb_format_as_of(s, sizeof(s), &v.numbers);
    int end = 14 + fb_text_width(&fb_font_text, s);
    CHECK(lit(end - 8, 210, end + 1, 232) && !lit(end + 1, 210, end + 10, 232));

    CHECK(WITH_RACE("\"Caf\xc3\xa9 5K\""));
    check_text(__LINE__, v.numbers.race, "Caf 5K");
    CHECK(WITH_RACE("\"\xe9\xa7\x85\""));
    check_text(__LINE__, v.numbers.race, "Race");
    CHECK(WITH_RACE("7") && v.numbers.race[0] == '\0');
}

static int write_bmp(const char *dir, const char *name)
{
    char path[512];
    snprintf(path, sizeof(path), "%s/%s.bmp", dir, name);
    FILE *f = fopen(path, "wb");
    if (f == NULL) {
        perror(path);
        return 1;
    }
    uint32_t size = 54 + FB_SCREEN_W * FB_SCREEN_H * 3;
    uint8_t h[54] = {'B', 'M', (uint8_t)size, (uint8_t)(size >> 8), (uint8_t)(size >> 16)};
    h[10] = 54, h[14] = 40, h[26] = 1, h[28] = 24;
    h[18] = (uint8_t)FB_SCREEN_W, h[19] = (uint8_t)(FB_SCREEN_W >> 8), h[22] = (uint8_t)FB_SCREEN_H;
    fwrite(h, 1, sizeof(h), f);
    for (int y = FB_SCREEN_H - 1; y >= 0; y--) {
        for (int x = 0; x < FB_SCREEN_W; x++) {
            uint16_t p = frame[y * FB_SCREEN_W + x];
            int r = p >> 11, g = (p >> 5) & 0x3F, b = p & 0x1F;
            uint8_t bgr[3] = {(uint8_t)(b << 3 | b >> 2), (uint8_t)(g << 2 | g >> 4), (uint8_t)(r << 3 | r >> 2)};
            fwrite(bgr, 1, 3, f);
        }
    }
    fclose(f);
    printf("wrote %s\n", path);
    return 0;
}

static int pictures(const char *dir)
{
    // Made-up numbers: the repository is public.
    fb_numbers_t r;
    if (!parse(EXAMPLE, &r)) {
        return 1;
    }
    fb_numbers_t rest = r, long_ago = r, never = {.date = r.date, .read = r.read, .read_offset = r.read_offset};
    rest.days_since = 1, rest.day_mi = 0, rest.week_mi = 9.3f, rest.year_mi = 312.4f, rest.month_mi = 27.8f;
    long_ago.days_since = 12, long_ago.day_mi = long_ago.week_mi = 0, long_ago.streak = 0;
    long_ago.month_mi = 4.2f, long_ago.year_mi = 1043;
    const fb_month_t nov = {2026, 11, 42.7f, 8.1f, 296.3f, 9, 17}, big = {2026, 10, 131, 26.2f, 1254, 21, 31};
    fb_numbers_t raced = r, long_race = r, rode = r;
    strcpy(raced.race, "Harvest Moon 5K");
    strcpy(long_race.race, "Ohio Valley Winter Classic Half Marathon");
    rode.days_since = 3, rode.day_mi = 0, rode.week_mi = 24.6f, rode.month_mi = 61.2f, rode.year_mi = 1480;
    const fb_month_t rides = {2026, 11, 118.4f, 31.5f, 1362, 6, 17};
    const fb_month_t none = {2026, 2, 0, 0, 11.2f, 0, 1};
    const struct {
        const char *name;
        fb_view_t view;
    } shots[] = {
        {"1-ran-today", {true, r, NULL, FB_LINK_UP, r.read, FB_RUNNING}},
        {"1b-raced-today", {true, raced, NULL, FB_LINK_UP, r.read, FB_RUNNING}},
        {"1c-a-long-name", {true, long_race, NULL, FB_LINK_UP, r.read, FB_RUNNING}},
        {"2-day-after", {true, rest, NULL, FB_LINK_UP, r.read, FB_RUNNING}},
        {"3-long-ago", {true, long_ago, NULL, FB_LINK_UP, r.read, FB_RUNNING}},
        {"4-old-no-broker", {true, rest, NULL, FB_LINK_NO_BROKER, r.read + 7200, FB_RUNNING}},
        {"5-no-runs-yet", {true, never, NULL, FB_LINK_UP, r.read, FB_RUNNING}},
        {"6-waiting-no-wifi", {.link = FB_LINK_NO_WIFI}},
        {"7-a-month", {true, r, &nov, FB_LINK_UP, r.read, FB_RUNNING}},
        {"8-a-big-month", {true, r, &big, FB_LINK_UP, r.read, FB_RUNNING}},
        {"9-an-empty-month", {true, r, &none, FB_LINK_UP, r.read, FB_RUNNING}},
        {"a-biking", {true, rode, NULL, FB_LINK_UP, r.read, FB_BIKING}},
        {"b-no-rides-yet", {true, never, NULL, FB_LINK_UP, r.read, FB_BIKING}},
        {"c-a-month-of-rides", {true, rode, &rides, FB_LINK_UP, r.read, FB_BIKING}},
    };
    int failed = 0;
    for (size_t i = 0; i < sizeof(shots) / sizeof(shots[0]); i++) {
        draw_frame(&shots[i].view);
        failed |= write_bmp(dir, shots[i].name);
    }
    return failed;
}

int main(int argc, char **argv)
{
    if (argc == 3 && strcmp(argv[1], "--pictures") == 0) {
        return pictures(argv[2]);
    }
    test_parse();
    test_old();
    test_words();
    test_draw();
    test_events();
    test_new_run();
    test_awake();
    test_months();
    test_swipe();
    test_touch_map();
    test_race();
    printf("%d checks, %d failed\n", checks, failures);
    return failures != 0;
}
