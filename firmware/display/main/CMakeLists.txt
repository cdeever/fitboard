idf_component_register(
    SRCS "main.c"
         "app/events/event_format.c"
         "app/events/event_log.c"
         "app/running/running.c"
         "app/screen/screen.c"
         "app/ui/draw.c"
         "app/ui/fonts.c"
         "config/credentials.c"
         "hardware/panel.c"
         "network/clock.c"
         "network/mqtt.c"
         "network/wifi.c"
    INCLUDE_DIRS "app/events" "app/running" "app/screen" "app/ui" "config" "hardware" "network"
    REQUIRES nvs_flash esp_wifi esp_netif esp_event esp_timer esp_app_format
             esp_lcd esp_driver_spi esp_driver_gpio mqtt cjson
)
