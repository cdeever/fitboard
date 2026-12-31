// Copied from the cover screen in github.com/cdeever/eds (ADR-0004): a fix to
// one is owed to the other.
//
// Credentials, read from NVS at boot rather than compiled into the image.
//
// The two secrets - the WiFi key and the broker password - come from NVS and
// from nowhere else. There is no Kconfig option for either, so there is no way
// to compile one in: the image can be built, cached, copied and handed around
// without care, and sdkconfig cannot hold a live secret however it is edited.
//
// What is not secret - the SSID, the broker URI, the account name - keeps a
// Kconfig default, used for any of them that was not provisioned.
//
// Provisioned with `make provision`, from what the tenant issued,
// which writes the `creds` partition directly and never touches the build.
#pragma once

#include <stdbool.h>

#include "esp_err.h"

// The partition, namespace and key names are the contract between this module
// and tools/provision.py. Changing one side alone does not fail loudly - it
// reads as an unprovisioned screen - so change both together.
#define FB_CRED_PARTITION "creds"
#define FB_CRED_NAMESPACE "display"

#define FB_CRED_KEY_WIFI_SSID "wifi_ssid"
#define FB_CRED_KEY_WIFI_PASS "wifi_pass"
#define FB_CRED_KEY_MQTT_URI  "mqtt_uri"
#define FB_CRED_KEY_MQTT_USER "mqtt_user"
#define FB_CRED_KEY_MQTT_PASS "mqtt_pass"
#define FB_CRED_KEY_MQTT_CA   "mqtt_ca"

// credentials_load reads the creds partition into memory. It is not an
// error for the partition to be absent or empty: an unprovisioned screen has
// no keys and says so, because a screen that refuses to boot without
// credentials is harder to diagnose than one that boots, lights its panel and
// cannot associate.
//
// Must be called before any accessor below, and before starting WiFi or MQTT.
esp_err_t credentials_load(void);

// True when at least one value came from NVS rather than from Kconfig.
bool credentials_provisioned(void);

const char *fb_cred_wifi_ssid(void);
const char *fb_cred_wifi_password(void);
const char *fb_cred_mqtt_uri(void);
const char *fb_cred_mqtt_username(void);
const char *fb_cred_mqtt_password(void);

// The CA the broker's certificate is verified against, as PEM, or NULL when
// there is none - in which case an mqtts:// connection fails rather than
// proceeding unverified.
//
// Provisioned beside the credentials rather than compiled in, because it is
// the site's and not the firmware's: Deevnet IoTaaS has re-rooted its PKI more
// than once, and each time that should cost a reprovision, not a rebuild of
// every display.
const char *fb_cred_mqtt_ca(void);
