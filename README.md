MQTT DLL for Windows (Go-based)

Overview
- This project builds a Windows DLL (mqttdll.dll) that exposes a small C API for connecting to an MQTT broker, subscribing, publishing, and receiving messages via a simple JSON queue.
- The DLL is implemented in Go using Eclipse Paho MQTT.
- Artifacts produced per target architecture (e.g., amd64):
  - out/windows-<arch>/mqttdll.dll
  - out/windows-<arch>/mqttdll.h (auto-generated C header with function prototypes)

Quick Links
- Usage from C/C++ (Windows): [usage_documentation/c_cpp.md](usage_documentation/c_cpp.md)
- Usage from C# (.NET on Windows): [usage_documentation/csharp.md](usage_documentation/csharp.md)
- Usage from Rust (Windows): [usage_documentation/rust.md](usage_documentation/rust.md)
- Usage from Go (calling the DLL on Windows): [usage_documentation/golang.md](usage_documentation/golang.md)

Build Instructions (Windows)
- Prerequisites:
  - Go 1.20+ (CGO enabled)
  - A C toolchain (required by cgo). On Windows this can be e.g. MSYS2/MinGW or Visual Studio Build Tools.
- Build via batch script (recommended for Windows):
  - build.bat build               # build amd64 and arm64 by default
  - build.bat build --arch=amd64  # build only for amd64
  - build.bat clean               # remove the out directory
- Build via Makefile (optional):
  - make build                    # builds for ARCHES (defaults: amd64 386 arm arm64)
  - make build ARCHES="amd64"     # build for specific arch
  - make clean

Runtime Files
- You may need TLS materials if your broker uses TLS mutual auth:
  - root_certificate.pem (CA)
  - device_certificate.pem.crt (client cert)
  - private_key.pem.key (client key)
- These are referenced by file path when connecting (see API below). They can be left blank if not required by your broker.

Exported C API (from mqttdll.h)
- int MQTT_InitAndConnect(char* clientID, char* brokerURL, char* username, char* password, char* caFile, char* certFile, char* keyFile, int insecureSkipVerify)
  - Connects to the broker and initializes the client if not already connected.
  - All strings are UTF-8 encoded C strings (char*), pass NULL or "" if not used.
  - brokerURL examples: "ssl://host:8883", "tls://host:8883", "tcp://host:1883".
  - insecureSkipVerify: 0 or 1. Use 0 in production.
  - Returns 0 on success, non-zero on failure. Call MQTT_LastError() for details.
- int MQTT_IsConnected(void)
  - Returns 1 if connected, else 0.
- int MQTT_Subscribe(char* topic, int qos)
  - Subscribes to topic at QoS 0/1/2. Returns 0 on success.
- int MQTT_Publish(char* topic, char* payload, int qos, int retained)
  - Publishes payload to topic with QoS 0/1/2 and retained flag 0/1. Returns 0 on success.
  - Note: payload is treated as UTF-8 text in this API. For true binary publish you would extend the DLL to accept a pointer+length.
- char* MQTT_GetNextMessageJSON(void)
  - Pops the next received message from an internal queue.
  - Returns a malloc'ed C string containing JSON, or NULL if the queue is empty.
  - You MUST free the returned pointer using MQTT_FreeCString.
- void MQTT_Disconnect(void)
  - Disconnects (if connected) and clears the internal message queue.
- char* MQTT_LastError(void)
  - Returns a malloc'ed C string containing the last error message set by the DLL.
  - You MUST free the returned pointer using MQTT_FreeCString.
- void MQTT_FreeCString(char* s)
  - Frees strings returned by MQTT_GetNextMessageJSON and MQTT_LastError.

Message JSON Schema
- Each dequeued message (from MQTT_GetNextMessageJSON) looks like:
  {"topic":"a/b","payload_base64":"SGVsbG8=","qos":0,"retain":false,"ts_unix":1694360000}
- payload_base64 contains the message payload encoded with base64 so it is binary-safe.

Behavior and Notes
- Auto-reconnect is enabled; connection state is reflected by MQTT_IsConnected().
- Clean session is used; there is no session persistence beyond the process lifetime.
- Environment: Set MQTT_DEBUG=1 (or true/yes) to enable debug logging from the DLL to stderr.
- Threading: The DLL is safe to call from multiple threads for the provided operations; received messages are queued internally with locking.

Examples
- See the language-specific usage guides in usage_documentation/ for complete, runnable snippets for C/C++, C#, Rust, and Go (calling the DLL).

License
- This repository contains third-party dependencies via Go modules. Your usage should comply with their licenses as applicable.
