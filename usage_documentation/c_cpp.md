Using mqttdll.dll from C/C++ on Windows

Overview
- This guide shows how to load and call the DLL at runtime using LoadLibrary/GetProcAddress. This avoids needing an import library (.lib).
- All strings are UTF-8 C strings (char*). Ensure you pass UTF-8.
- Free any strings returned by the DLL with MQTT_FreeCString.

Exported API (from mqttdll.h)
- int MQTT_InitAndConnect(char* clientID, char* brokerURL, char* username, char* password, char* caFile, char* certFile, char* keyFile, int insecureSkipVerify)
- int MQTT_IsConnected(void)
- int MQTT_Subscribe(char* topic, int qos)
- int MQTT_Publish(char* topic, char* payload, int qos, int retained)
- char* MQTT_GetNextMessageJSON(void)
- void MQTT_Disconnect(void)
- char* MQTT_LastError(void)
- void MQTT_FreeCString(char* s)

Runtime loading example (C++)
```cplusplus
// mqtt_example.cpp
// Build with: cl /EHsc mqtt_example.cpp
#include <windows.h>
#include <iostream>
#include <string>
#include <vector>

typedef int   (__cdecl *MQTT_InitAndConnect_Fn)(char*, char*, char*, char*, char*, char*, char*, int);
typedef int   (__cdecl *MQTT_IsConnected_Fn)(void);
typedef int   (__cdecl *MQTT_Subscribe_Fn)(char*, int);
typedef int   (__cdecl *MQTT_Publish_Fn)(char*, char*, int, int);
typedef char* (__cdecl *MQTT_GetNextMessageJSON_Fn)(void);
typedef void  (__cdecl *MQTT_Disconnect_Fn)(void);
typedef char* (__cdecl *MQTT_LastError_Fn)(void);
typedef void  (__cdecl *MQTT_FreeCString_Fn)(char*);

static std::string from_cstr_utf8(const char* s) {
    return s ? std::string(s) : std::string();
}

int main() {
    // Ensure mqttdll.dll is next to the EXE or in PATH
    HMODULE h = LoadLibraryA("mqttdll.dll");
    if (!h) { std::cerr << "Failed to load mqttdll.dll\n"; return 1; }

    auto MQTT_InitAndConnect     = (MQTT_InitAndConnect_Fn)GetProcAddress(h, "MQTT_InitAndConnect");
    auto MQTT_IsConnected        = (MQTT_IsConnected_Fn)     GetProcAddress(h, "MQTT_IsConnected");
    auto MQTT_Subscribe          = (MQTT_Subscribe_Fn)       GetProcAddress(h, "MQTT_Subscribe");
    auto MQTT_Publish            = (MQTT_Publish_Fn)         GetProcAddress(h, "MQTT_Publish");
    auto MQTT_GetNextMessageJSON = (MQTT_GetNextMessageJSON_Fn)GetProcAddress(h, "MQTT_GetNextMessageJSON");
    auto MQTT_Disconnect         = (MQTT_Disconnect_Fn)      GetProcAddress(h, "MQTT_Disconnect");
    auto MQTT_LastError          = (MQTT_LastError_Fn)       GetProcAddress(h, "MQTT_LastError");
    auto MQTT_FreeCString        = (MQTT_FreeCString_Fn)     GetProcAddress(h, "MQTT_FreeCString");

    if (!MQTT_InitAndConnect || !MQTT_IsConnected || !MQTT_Subscribe || !MQTT_Publish ||
        !MQTT_GetNextMessageJSON || !MQTT_Disconnect || !MQTT_LastError || !MQTT_FreeCString) {
        std::cerr << "Missing required exports in mqttdll.dll\n"; return 2;
    }

    // Connect
    int rc = MQTT_InitAndConnect(
        (char*)"example-client",
        (char*)"ssl://your-broker:8883",
        (char*)"", (char*)"",                      // username, password if needed
        (char*)"root_certificate.pem",              // CA file path or ""
        (char*)"device_certificate.pem.crt",        // client cert or ""
        (char*)"private_key.pem.key",               // client key or ""
        0                                           // insecureSkipVerify (0 = verify server certs)
    );
    if (rc != 0) {
        char* err = MQTT_LastError();
        std::cerr << "Connect error: " << from_cstr_utf8(err) << "\n";
        MQTT_FreeCString(err);
        return 3;
    }

    std::cout << "Connected? " << MQTT_IsConnected() << "\n";

    // Subscribe and publish
    MQTT_Subscribe((char*)"demo/topic", 0);
    MQTT_Publish((char*)"demo/topic", (char*)"Hello from C++", 0, 0);

    // Poll messages
    for (int i = 0; i < 50; ++i) {
        char* json = MQTT_GetNextMessageJSON();
        if (json) {
            std::cout << "Message: " << json << "\n";
            MQTT_FreeCString(json);
            break;
        }
        Sleep(100);
    }

    MQTT_Disconnect();
    FreeLibrary(h);
    return 0;
}
```

Notes
- Place mqttdll.dll next to your executable or add its folder to PATH.
- Linking statically at build time requires an import library (.lib). The Go c-shared toolchain typically emits the .dll and .h; if you need a .lib, prefer runtime loading or generate an import library using tools like lib.exe (from Visual Studio) or gendef/dlltool.
- Strings must be UTF-8. Convert from wide strings as needed.
