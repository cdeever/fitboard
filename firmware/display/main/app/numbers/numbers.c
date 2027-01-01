#include "numbers.h"

#include <math.h>
#include <stdio.h>
#include <string.h>

#include "cJSON.h"

#define DAY_S 86400

// Days from 1970-01-01 to a date, by the usual count of days in 400 years
// from a March 1st.
static int64_t days_from_date(fb_date_t d)
{
    int y = d.month <= 2 ? d.year - 1 : d.year;
    int era = y / 400;
    int yoe = y - era * 400;
    int doy = (153 * (d.month + (d.month > 2 ? -3 : 9)) + 2) / 5 + d.day - 1;
    int doe = yoe * 365 + yoe / 4 - yoe / 100 + doy;
    return (int64_t)era * 146097 + doe - 719468;
}

static fb_date_t date_from_days(int64_t days)
{
    days += 719468;
    int era = (int)(days / 146097);
    int doe = (int)(days - (int64_t)era * 146097);
    int yoe = (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365;
    int doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    int mp = (5 * doy + 2) / 153;
    fb_date_t d = {
        .day = doy - (153 * mp + 2) / 5 + 1,
        .month = mp < 10 ? mp + 3 : mp - 9,
    };
    d.year = yoe + era * 400 + (d.month <= 2 ? 1 : 0);
    return d;
}

static bool date_is_real(fb_date_t d)
{
    if (d.year < 2000 || d.year > 2999 || d.month < 1 || d.month > 12 || d.day < 1) {
        return false;
    }
    // February 30th comes back as March's.
    fb_date_t back = date_from_days(days_from_date(d));
    return back.month == d.month && back.day == d.day;
}

static bool parse_date(const cJSON *v, fb_date_t *out)
{
    int end = 0;
    return cJSON_IsString(v) &&
           sscanf(v->valuestring, "%4d-%2d-%2d%n", &out->year, &out->month, &out->day, &end) == 3 &&
           end == 10 && v->valuestring[end] == '\0' && date_is_real(*out);
}

// RFC 3339 to the second: 2027-01-09T08:45:12-05:00, or with a Z.
static bool parse_time(const cJSON *v, int64_t *at, int *offset)
{
    fb_date_t d;
    int h, m, s, end = 0;
    if (!cJSON_IsString(v) ||
        sscanf(v->valuestring, "%4d-%2d-%2dT%2d:%2d:%2d%n", &d.year, &d.month, &d.day, &h, &m, &s, &end) != 6 ||
        end != 19 || !date_is_real(d) || h < 0 || h > 23 || m < 0 || m > 59 || s < 0 || s > 60) {
        return false;
    }
    const char *zone = v->valuestring + end;
    if (strcmp(zone, "Z") == 0) {
        *offset = 0;
    } else {
        int oh, om, zone_end = 0;
        if ((zone[0] != '+' && zone[0] != '-') || sscanf(zone + 1, "%2d:%2d%n", &oh, &om, &zone_end) != 2 ||
            zone_end != 5 || zone[6] != '\0' || oh < 0 || oh > 14 || om < 0 || om > 59) {
            return false;
        }
        *offset = (zone[0] == '-' ? -1 : 1) * (oh * 3600 + om * 60);
    }
    *at = days_from_date(d) * DAY_S + h * 3600 + m * 60 + s - *offset;
    return true;
}

static bool parse_miles(const cJSON *miles, const char *name, float *out)
{
    const cJSON *v = cJSON_GetObjectItemCaseSensitive(miles, name);
    if (!cJSON_IsNumber(v) || !(v->valuedouble >= 0 && v->valuedouble < 100000)) {
        return false;
    }
    *out = (float)v->valuedouble;
    return true;
}

static bool parse_count(const cJSON *v, int *out)
{
    if (!cJSON_IsNumber(v) || !(v->valuedouble >= 0 && v->valuedouble < 100000) ||
        v->valuedouble != floor(v->valuedouble)) {
        return false;
    }
    *out = v->valueint;
    return true;
}

// copy_ascii keeps what the display has letters for.
static void copy_ascii(char *out, size_t size, const char *s)
{
    size_t n = 0;
    for (; *s != '\0' && n + 1 < size; s++) {
        if (*s >= 32 && *s < 127) {
            out[n++] = *s;
        }
    }
    out[n] = '\0';
}

bool fb_numbers_parse(const char *json, size_t len, fb_numbers_t *out)
{
    cJSON *root = cJSON_ParseWithLength(json, len);
    fb_numbers_t r = {0};
    const cJSON *miles = cJSON_GetObjectItemCaseSensitive(root, "miles");
    const cJSON *since = cJSON_GetObjectItemCaseSensitive(root, "days_since");

    // Null is that there has been none yet. Missing is a broken message.
    r.ever = !cJSON_IsNull(since);
    bool ok = parse_date(cJSON_GetObjectItemCaseSensitive(root, "date"), &r.date) &&
              parse_miles(miles, "day", &r.day_mi) && parse_miles(miles, "week", &r.week_mi) &&
              parse_miles(miles, "month", &r.month_mi) && parse_miles(miles, "year", &r.year_mi) &&
              (!r.ever || parse_count(since, &r.days_since)) &&
              parse_count(cJSON_GetObjectItemCaseSensitive(root, "streak"), &r.streak) &&
              parse_time(cJSON_GetObjectItemCaseSensitive(root, "read"), &r.read, &r.read_offset);
    const cJSON *race = cJSON_GetObjectItemCaseSensitive(root, "race");
    if (cJSON_IsString(race)) {
        copy_ascii(r.race, sizeof(r.race), race->valuestring);
        if (r.race[0] == '\0') {
            snprintf(r.race, sizeof(r.race), "Race"); // a name in other letters
        }
    }
    cJSON_Delete(root);
    if (ok) {
        *out = r;
    }
    return ok;
}

static bool parse_month(const cJSON *v, fb_month_t *out)
{
    const cJSON *name = cJSON_GetObjectItemCaseSensitive(v, "month");
    const cJSON *count = cJSON_GetObjectItemCaseSensitive(v, "runs");
    if (count == NULL) {
        count = cJSON_GetObjectItemCaseSensitive(v, "rides");
    }
    int end = 0;
    return cJSON_IsString(name) &&
           sscanf(name->valuestring, "%4d-%2d%n", &out->year, &out->month, &end) == 2 &&
           end == 7 && name->valuestring[end] == '\0' &&
           date_is_real((fb_date_t){out->year, out->month, 1}) &&
           parse_miles(v, "miles", &out->miles) && parse_miles(v, "longest", &out->longest_mi) &&
           parse_miles(v, "year", &out->year_mi) &&
           parse_count(count, &out->count) &&
           parse_count(cJSON_GetObjectItemCaseSensitive(v, "active"), &out->active);
}

bool fb_months_parse(const char *json, size_t len, fb_months_t *out)
{
    cJSON *root = cJSON_ParseWithLength(json, len);
    const cJSON *list = cJSON_GetObjectItemCaseSensitive(root, "months");
    // Checked whole before any of it is kept, without a second copy.
    bool ok = cJSON_IsArray(list);
    const cJSON *v;
    fb_month_t m;
    cJSON_ArrayForEach(v, list)
    {
        ok = ok && parse_month(v, &m);
    }
    if (ok) {
        out->count = 0;
        cJSON_ArrayForEach(v, list)
        {
            if (out->count < FB_MONTHS_MAX) {
                parse_month(v, &out->months[out->count++]);
            }
        }
    }
    cJSON_Delete(root);
    return ok;
}

bool fb_numbers_is_old(const fb_numbers_t *r, int64_t now)
{
    int64_t began = days_from_date(r->date) * DAY_S - r->read_offset;
    if (now == 0) {
        now = began; // it is at least that late
    } else if (now >= began + DAY_S + 60) {
        return true; // the day is over, and midnight's message did not come
    }
    return now - r->read > FB_OLD_AFTER_S;
}

bool fb_numbers_has_new(const fb_numbers_t *before, const fb_numbers_t *now)
{
    if (!now->ever) {
        return false;
    }
    return !before->ever || now->days_since < before->days_since ||
           // Miles come in hundredths.
           (now->date.year == before->date.year && now->year_mi > before->year_mi + 0.005f);
}

void fb_numbers_read_at(const fb_numbers_t *r, fb_date_t *date, int *hour, int *minute)
{
    int64_t local = r->read + r->read_offset;
    int64_t days = local / DAY_S;
    int s = (int)(local - days * DAY_S);
    *date = date_from_days(days);
    *hour = s / 3600;
    *minute = s / 60 % 60;
}
