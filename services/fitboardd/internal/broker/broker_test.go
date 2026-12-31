package broker

import "testing"

func TestSettings(t *testing.T) {
	set := func(address, topic string) {
		t.Setenv("FB_MQTT_ADDRESS", address)
		t.Setenv("FB_MQTT_USERNAME", "u")
		t.Setenv("FB_MQTT_PASSWORD_FILE", "p")
		t.Setenv("FB_MQTT_CA_FILE", "c")
		t.Setenv("FB_MQTT_TOPIC", topic)
	}
	set("", "t")
	if s, err := FromEnv(); s != nil || err != nil {
		t.Errorf("no address: %v, %v; want no broker and no error", s, err)
	}
	set("broker", "t")
	if _, err := FromEnv(); err == nil {
		t.Error("an address with no port was accepted")
	}
	set("broker:8883", "")
	if _, err := FromEnv(); err == nil {
		t.Error("a missing topic was accepted")
	}
	set("broker:8883", "t/display/biking")
	if _, err := FromEnv(); err == nil {
		t.Error("a topic that is not the running screen's was accepted")
	}
	set("broker:8883", "t/display/running")
	if s, err := FromEnv(); err != nil || s.Topic != "t/display/running" || s.Username != "u" {
		t.Errorf("got %+v, %v", s, err)
	}
}
