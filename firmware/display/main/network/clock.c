#include "clock.h"

#include <time.h>

#include "esp_netif_sntp.h"
#include "sdkconfig.h"

// Before this no clock was set: the board starts in 1970.
#define PLAUSIBLE 1767225600 // 2026-01-01

esp_err_t fb_clock_start(void)
{
    esp_sntp_config_t config = ESP_NETIF_SNTP_DEFAULT_CONFIG(CONFIG_FB_NTP_SERVER);
    config.server_from_dhcp = true;
    config.renew_servers_after_new_IP = true;
    config.index_of_first_server = 1; // the network's own goes first
    config.ip_event_to_renew = IP_EVENT_STA_GOT_IP;
    return esp_netif_sntp_init(&config);
}

int64_t fb_clock_now(void)
{
    time_t now = time(NULL);
    return now >= PLAUSIBLE ? (int64_t)now : 0;
}
