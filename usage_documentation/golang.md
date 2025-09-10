Using mqttdll.dll from Go on Windows (call the DLL)

Overview
- While this project is written in Go, you might want to consume the compiled DLL from another Go process (without importing the Go module). This guide shows how to call the DLL using the syscall package to dynamically load and invoke its exported C functions.
- All strings expected by the DLL are UTF-8, NUL-terminated C strings.
- Any char* returned by the DLL must be freed by calling MQTT_FreeCString via the DLL.

Important notes
- This approach uses low-level Windows APIs and unsafe pointers. Prefer using the Go source directly if possible.
- Ensure the target architecture of your caller matches the DLL (e.g., both amd64).

Example code

```go
package main

import (
    "fmt"
    "syscall"
    "time"
    "unsafe"
)

func cStringBytes(s string) (*byte, error) {
    // syscall.BytePtrFromString returns UTF-8, NUL-terminated
    return syscall.BytePtrFromString(s)
}

func cStringToGoString(p uintptr) string {
    if p == 0 {
        return ""
    }
    // Read bytes until NUL
    bytes := make([]byte, 0, 256)
    for i := 0; ; i++ {
        b := *(*byte)(unsafe.Pointer(p + uintptr(i)))
        if b == 0 { break }
        bytes = append(bytes, b)
    }
    return string(bytes)
}

func main() {
    // Ensure mqttdll.dll is in the same folder or available via PATH
    dll := syscall.NewLazyDLL("mqttdll.dll")

    pInit := dll.NewProc("MQTT_InitAndConnect")
    pIsConn := dll.NewProc("MQTT_IsConnected")
    pSub := dll.NewProc("MQTT_Subscribe")
    pPub := dll.NewProc("MQTT_Publish")
    pNext := dll.NewProc("MQTT_GetNextMessageJSON")
    pDisc := dll.NewProc("MQTT_Disconnect")
    pLast := dll.NewProc("MQTT_LastError")
    pFree := dll.NewProc("MQTT_FreeCString")

    clientID, _ := cStringBytes("go-caller")
    broker, _ := cStringBytes("ssl://your-broker:8883")
    empty, _ := cStringBytes("")
    ca, _ := cStringBytes("root_certificate.pem")
    cert, _ := cStringBytes("device_certificate.pem.crt")
    key, _ := cStringBytes("private_key.pem.key")

    r1, _, _ := pInit.Call(
        uintptr(unsafe.Pointer(clientID)),
        uintptr(unsafe.Pointer(broker)),
        uintptr(unsafe.Pointer(empty)), // username
        uintptr(unsafe.Pointer(empty)), // password
        uintptr(unsafe.Pointer(ca)),
        uintptr(unsafe.Pointer(cert)),
        uintptr(unsafe.Pointer(key)),
        uintptr(0), // insecureSkipVerify = 0
    )
    if r1 != 0 {
        // Fetch last error (char*), convert to Go string, then free via DLL
        p, _, _ := pLast.Call()
        msg := cStringToGoString(p)
        pFree.Call(p)
        fmt.Println("Connect error:", msg)
        return
    }

    r1, _, _ = pIsConn.Call()
    fmt.Println("Connected?", r1 == 1)

    topic, _ := cStringBytes("demo/topic")
    payload, _ := cStringBytes("Hello from Go (DLL caller)")

    pSub.Call(uintptr(unsafe.Pointer(topic)), uintptr(0))
    pPub.Call(
        uintptr(unsafe.Pointer(topic)),
        uintptr(unsafe.Pointer(payload)),
        uintptr(0), // qos
        uintptr(0), // retained
    )

    // Poll for a message for up to ~5s
    for i := 0; i < 50; i++ {
        p, _, _ := pNext.Call()
        if p != 0 {
            json := cStringToGoString(p)
            pFree.Call(p)
            fmt.Println("Message:", json)
            break
        }
        time.Sleep(100 * time.Millisecond)
    }

    pDisc.Call()
}
```

Troubleshooting
- If calls fail with syscall.Errno 126/127, the DLL may not be located. Place mqttdll.dll next to your .exe or add its folder to PATH.
- Architecture must match (amd64 vs arm64). Build the DLL accordingly with build.bat or Makefile.
- If you need richer interop (e.g., binary payloads), you can extend the DLL API and regenerate the header by rebuilding.
