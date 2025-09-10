// mqttdll.go
package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strings"
	"sync"
	"time"
	"unsafe"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// --- internal state ---

type message struct {
	Topic   string `json:"topic"`
	Payload string `json:"payload_base64"` // payload is base64 so it's binary-safe
	QoS     byte   `json:"qos"`
	Retain  bool   `json:"retain"`
	TS      int64  `json:"ts_unix"`
}

var (
	client      mqtt.Client
	msgQueue    = make([]message, 0, 1024)
	qMu         sync.Mutex
	isConnected bool
)

// --- debug logging (opt-in via MQTT_DEBUG env) ---
var debugEnabled bool

func init() {
	v := os.Getenv("MQTT_DEBUG")
	if v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "yes") {
		debugEnabled = true
	}
	if debugEnabled {
		log.Printf("[mqttdll] DLL loaded at %s", time.Now().Format(time.RFC3339))
	}
}

func dbg(format string, args ...interface{}) {
	if debugEnabled {
		log.Printf("[mqttdll] "+format, args...)
	}
}

// push into queue (drop oldest if very large)
func enqueue(m message) {
	qMu.Lock()
	defer qMu.Unlock()
	if len(msgQueue) > 8192 {
		msgQueue = msgQueue[4096:] // trim to prevent unbounded growth
	}
	msgQueue = append(msgQueue, m)
}

// pop from queue
func dequeue() (message, bool) {
	qMu.Lock()
	defer qMu.Unlock()
	if len(msgQueue) == 0 {
		return message{}, false
	}
	m := msgQueue[0]
	msgQueue = msgQueue[1:]
	return m, true
}

// build TLS config (any file can be "", they’re optional)
func tlsConfig(caFile, certFile, keyFile string, insecureSkipVerify bool) (*tls.Config, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: insecureSkipVerify} // set to false in prod

	// Root CA
	if caFile != "" {
		caPem, err := ioutil.ReadFile(caFile)
		if err != nil {
			return nil, fmt.Errorf("read CA: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(caPem) {
			return nil, errors.New("append CA failed")
		}
		cfg.RootCAs = pool
	}

	// Client cert
	if certFile != "" && keyFile != "" {
		certificate, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			return nil, fmt.Errorf("load client cert: %w", err)
		}
		cfg.Certificates = []tls.Certificate{certificate}
	}

	return cfg, nil
}

// MQTT_InitAndConnect creates a client and connects to the broker.
// Parameters (all C strings; use NULL or "" if not needed):
//   - clientID
//   - brokerURL (e.g. "ssl://hostname:8883" or "tls://hostname:8883")
//   - username
//   - password
//   - caFile       (path to CA pem)
//   - certFile     (path to client cert pem)
//   - keyFile      (path to client key pem)
//   - insecureSkipVerify (0 or 1) -> use 0 in production
//
// Returns: 0 on success, nonzero on error. Use MQTT_LastError() to read the last error string.
//
//export MQTT_InitAndConnect
func MQTT_InitAndConnect(
	clientID *C.char,
	brokerURL *C.char,
	username *C.char,
	password *C.char,
	caFile *C.char,
	certFile *C.char,
	keyFile *C.char,
	insecureSkipVerify C.int,
) C.int {
	err := func() error {
		if client != nil && client.IsConnectionOpen() {
			return nil
		}
		goID := C.GoString(clientID)
		goURL := C.GoString(brokerURL)
		goUser := C.GoString(username)
		goPass := C.GoString(password)
		goCA := C.GoString(caFile)
		goCert := C.GoString(certFile)
		goKey := C.GoString(keyFile)
		goInsecure := insecureSkipVerify != 0

		tcfg, err := tlsConfig(goCA, goCert, goKey, goInsecure)
		if err != nil {
			setLastErr(err)
			return err
		}

		opts := mqtt.NewClientOptions()
		opts.AddBroker(goURL)
		opts.SetClientID(goID)
		if goUser != "" {
			opts.SetUsername(goUser)
			opts.SetPassword(goPass)
		}
		opts.SetTLSConfig(tcfg)
		opts.SetAutoReconnect(true)
		opts.SetCleanSession(true)
		opts.SetConnectTimeout(10 * time.Second)
		opts.SetKeepAlive(30 * time.Second)
		opts.SetMaxReconnectInterval(30 * time.Second)

		// Default message handler (also works if you Subscribe without a handler)
		opts.SetDefaultPublishHandler(func(_ mqtt.Client, m mqtt.Message) {
			enqueue(message{
				Topic:   m.Topic(),
				Payload: base64.StdEncoding.EncodeToString(m.Payload()),
				QoS:     m.Qos(),
				Retain:  m.Retained(),
				TS:      time.Now().Unix(),
			})
		})

		// Connection handlers
		opts.OnConnectionLost = func(_ mqtt.Client, err error) {
			isConnected = false
			if err != nil {
				setLastErr(fmt.Errorf("connection lost: %w", err))
			}
		}
		opts.OnConnect = func(_ mqtt.Client) { isConnected = true }

		client = mqtt.NewClient(opts)
		tok := client.Connect()
		if ok := tok.WaitTimeout(15 * time.Second); !ok {
			err = errors.New("connect timeout")
		} else {
			err = tok.Error()
		}
		if err != nil {
			setLastErr(err)
			return err
		}
		return nil
	}()
	if err != nil {
		return 1
	}
	return 0
}

//export MQTT_IsConnected
func MQTT_IsConnected() C.int {
	if client != nil && client.IsConnectionOpen() && isConnected {
		return 1
	}
	return 0
}

// topic: C string, qos: 0/1/2
// Returns 0 on success
//
//export MQTT_Subscribe
func MQTT_Subscribe(topic *C.char, qos C.int) C.int {
	if client == nil {
		setLastErr(errors.New("client not initialized"))
		return 1
	}
	tok := client.Subscribe(C.GoString(topic), byte(qos), nil)
	if ok := tok.WaitTimeout(10 * time.Second); !ok {
		setLastErr(errors.New("subscribe timeout"))
		return 2
	}
	if err := tok.Error(); err != nil {
		setLastErr(err)
		return 3
	}
	return 0
}

// topic, payload; qos=0/1/2; retained=0/1
// payload can be arbitrary bytes; pass as a pointer + length from the host language.
// For simplicity here we accept a C string (UTF-8 text). If you need binary, expose another method.
//
//export MQTT_Publish
func MQTT_Publish(topic *C.char, payload *C.char, qos C.int, retained C.int) C.int {
	if client == nil {
		setLastErr(errors.New("client not initialized"))
		return 1
	}
	tok := client.Publish(C.GoString(topic), byte(qos), retained != 0, C.GoString(payload))
	if ok := tok.WaitTimeout(10 * time.Second); !ok {
		setLastErr(errors.New("publish timeout"))
		return 2
	}
	if err := tok.Error(); err != nil {
		setLastErr(err)
		return 3
	}
	return 0
}

// Returns a malloc'd C string (JSON) or NULL if queue empty.
// Caller must free with MQTT_FreeCString.
// Example JSON:
// {"topic":"a/b","payload_base64":"SGVsbG8=","qos":0,"retain":false,"ts_unix":1694360000}
//
//export MQTT_GetNextMessageJSON
func MQTT_GetNextMessageJSON() *C.char {
	m, ok := dequeue()
	if !ok {
		return nil
	}
	b, _ := json.Marshal(m)
	cs := C.CString(string(b))
	return cs
}

//export MQTT_Disconnect
func MQTT_Disconnect() {
	if client != nil {
		client.Disconnect(250)
		client = nil
		isConnected = false
	}
	qMu.Lock()
	msgQueue = msgQueue[:0]
	qMu.Unlock()
}

// --- error helpers ---

var (
	errMu    sync.Mutex
	lastErrS string
)

func setLastErr(e error) {
	errMu.Lock()
	defer errMu.Unlock()
	lastErrS = e.Error()
}

// Returns a malloc'd C string with the last error message, or empty string.
// Caller must free with MQTT_FreeCString.
//
//export MQTT_LastError
func MQTT_LastError() *C.char {
	errMu.Lock()
	defer errMu.Unlock()
	return C.CString(lastErrS)
}

//export MQTT_FreeCString
func MQTT_FreeCString(s *C.char) {
	if s != nil {
		C.free(unsafe.Pointer(s))
	}
}

// Required for -buildmode=c-shared
func main() {}
