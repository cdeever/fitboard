// Package broker sends the display's messages to the MQTT broker. It is the
// only package that speaks MQTT.
package broker

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/cdeever/fitboard/services/fitboardd/internal/screen"
)

const (
	answerWithin = 10 * time.Second
	running      = "running"
)

// Settings say where the broker is, who we are to it, and what we send to.
type Settings struct {
	Address      string // host:port
	Username     string
	PasswordFile string
	CAFile       string // the root the broker's certificate chains to
	// Topic is the running screen's message, and ends in "running". The others
	// are beside it, each with its own name in that place.
	Topic string
}

// FromEnv reads the settings. It returns nil when FB_MQTT_ADDRESS is unset:
// then there is no broker, and nothing is sent.
func FromEnv() (*Settings, error) {
	s := &Settings{Address: os.Getenv("FB_MQTT_ADDRESS")}
	if s.Address == "" {
		return nil, nil
	}
	if _, _, err := net.SplitHostPort(s.Address); err != nil {
		return nil, fmt.Errorf("FB_MQTT_ADDRESS: %w", err)
	}
	for name, v := range map[string]*string{
		"FB_MQTT_USERNAME": &s.Username, "FB_MQTT_PASSWORD_FILE": &s.PasswordFile,
		"FB_MQTT_CA_FILE": &s.CAFile, "FB_MQTT_TOPIC": &s.Topic,
	} {
		if *v = os.Getenv(name); *v == "" {
			return nil, fmt.Errorf("%s is not set, and FB_MQTT_ADDRESS is", name)
		}
	}
	if !strings.HasSuffix(s.Topic, "/"+running) {
		return nil, fmt.Errorf("FB_MQTT_TOPIC is %q; it must end in /%s", s.Topic, running)
	}
	return s, nil
}

// Client is a connection to the broker that is kept up.
type Client struct {
	mqtt   mqtt.Client
	prefix string // of every topic, up to the message's name
}

// Dial starts connecting, and goes on trying in the background. connected is
// called on every connection, the first included.
func Dial(s *Settings, connected func(), log *slog.Logger) (*Client, error) {
	password, err := os.ReadFile(s.PasswordFile)
	if err != nil {
		return nil, err
	}
	pem, err := os.ReadFile(s.CAFile)
	if err != nil {
		return nil, err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("%s holds no certificate", s.CAFile)
	}
	host, err := os.Hostname()
	if err != nil {
		return nil, err
	}
	o := mqtt.NewClientOptions().
		AddBroker("ssl://" + s.Address).
		// The broker drops the older of two connections with one id.
		SetClientID(s.Username + "-" + host).
		SetUsername(s.Username).
		SetPassword(strings.TrimSpace(string(password))).
		SetTLSConfig(&tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}).
		SetConnectRetry(true).
		SetConnectRetryInterval(30 * time.Second).
		SetMaxReconnectInterval(time.Minute).
		SetConnectTimeout(answerWithin).
		SetWriteTimeout(answerWithin).
		SetConnectionNotificationHandler(func(_ mqtt.Client, n mqtt.ConnectionNotification) {
			if f, ok := n.(mqtt.ConnectionNotificationFailed); ok {
				log.Error("connecting to the broker failed", "err", f.Reason)
			}
		}).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) {
			log.Error("lost the broker", "err", err)
		}).
		SetOnConnectHandler(func(mqtt.Client) {
			log.Info("connected to the broker", "address", s.Address)
			connected()
		})
	c := &Client{mqtt: mqtt.NewClient(o), prefix: strings.TrimSuffix(s.Topic, running)}
	c.mqtt.Connect()
	return c, nil
}

// Send publishes the messages, retained, and waits for the broker to have
// them. With no connection it sends nothing and returns false: a message
// queued now would be old by the time it went.
func (c *Client) Send(messages []screen.Message) (bool, error) {
	if !c.mqtt.IsConnectionOpen() {
		return false, nil
	}
	for _, m := range messages {
		t := c.mqtt.Publish(c.prefix+m.Name, 1, true, m.Payload)
		if !t.WaitTimeout(answerWithin) {
			return false, errors.New("the broker did not answer")
		}
		if t.Error() != nil {
			return false, t.Error()
		}
	}
	return true, nil
}

// Close ends the connection.
func (c *Client) Close() { c.mqtt.Disconnect(250) }
