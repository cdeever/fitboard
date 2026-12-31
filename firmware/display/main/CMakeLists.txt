idf_component_register(
    SRCS "main.c"
         "app/awake/awake.c"
         "app/events/event_format.c"
         "app/events/event_log.c"
         "app/numbers/numbers.c"
         "app/screen/screen.c"
         "app/touch/swipe.c"
         "app/touch/touch_map.c"
         "app/ui/draw.c"
         "app/ui/fonts.c"
         "config/credentials.c"
         "hardware/panel.c"
         "hardware/touch.c"
         "network/clock.c"
         "network/mqtt.c"
         "network/wifi.c"
    INCLUDE_DIRS "app/awake" "app/events" "app/numbers" "app/screen" "app/touch" "app/ui" "config" "hardware" "network"
    REQUIRES nvs_flash esp_wifi esp_netif esp_event esp_timer esp_app_format
             esp_lcd esp_driver_spi esp_driver_gpio mqtt cjson
)
