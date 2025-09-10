Using mqttdll.dll from Rust (Windows)

Overview
- This guide shows how to load the DLL dynamically at runtime using the libloading crate.
- All strings for input must be UTF-8 C strings (CString).
- Any char* returned by the DLL must be freed by calling MQTT_FreeCString via the DLL.

Add dependency
- Cargo.toml:
  [dependencies]
  libloading = "0.8"

Function types

```rust
use std::ffi::{CString, CStr};
use std::os::raw::{c_char, c_int};
use libloading::{Library, Symbol};

// Function pointer types (cdecl by default on x86_64 Windows)
type MQTT_InitAndConnect = unsafe extern "C" fn(
    client_id: *const c_char,
    broker_url: *const c_char,
    username: *const c_char,
    password: *const c_char,
    ca_file: *const c_char,
    cert_file: *const c_char,
    key_file: *const c_char,
    insecure_skip_verify: c_int,
) -> c_int;

type MQTT_IsConnected = unsafe extern "C" fn() -> c_int;
type MQTT_Subscribe = unsafe extern "C" fn(topic: *const c_char, qos: c_int) -> c_int;
type MQTT_Publish = unsafe extern "C" fn(topic: *const c_char, payload: *const c_char, qos: c_int, retained: c_int) -> c_int;
type MQTT_GetNextMessageJSON = unsafe extern "C" fn() -> *mut c_char;
type MQTT_Disconnect = unsafe extern "C" fn();
type MQTT_LastError = unsafe extern "C" fn() -> *mut c_char;
type MQTT_FreeCString = unsafe extern "C" fn(s: *mut c_char);

Helper to own returned strings

unsafe fn take_cstring_and_free(ptr: *mut c_char, free_fn: Symbol<MQTT_FreeCString>) -> Option<String> {
    if ptr.is_null() { return None; }
    let s = CStr::from_ptr(ptr).to_string_lossy().to_string();
    free_fn(ptr);
    Some(s)
}

Example usage

fn main() -> Result<(), Box<dyn std::error::Error>> {
    // Ensure mqttdll.dll is in the current dir or PATH
    let lib = unsafe { Library::new("mqttdll.dll") }?;

    let init_and_connect: Symbol<MQTT_InitAndConnect> = unsafe { lib.get(b"MQTT_InitAndConnect") }?;
    let is_connected:     Symbol<MQTT_IsConnected>     = unsafe { lib.get(b"MQTT_IsConnected") }?;
    let subscribe:        Symbol<MQTT_Subscribe>       = unsafe { lib.get(b"MQTT_Subscribe") }?;
    let publish:          Symbol<MQTT_Publish>         = unsafe { lib.get(b"MQTT_Publish") }?;
    let next_json:        Symbol<MQTT_GetNextMessageJSON> = unsafe { lib.get(b"MQTT_GetNextMessageJSON") }?;
    let disconnect:       Symbol<MQTT_Disconnect>      = unsafe { lib.get(b"MQTT_Disconnect") }?;
    let last_error:       Symbol<MQTT_LastError>       = unsafe { lib.get(b"MQTT_LastError") }?;
    let free_cstr:        Symbol<MQTT_FreeCString>     = unsafe { lib.get(b"MQTT_FreeCString") }?;

    let client_id = CString::new("rust-client")?;
    let broker = CString::new("ssl://your-broker:8883")?;

    let empty = CString::new("")?;
    let ca = CString::new("root_certificate.pem")?;
    let cert = CString::new("device_certificate.pem.crt")?;
    let key = CString::new("private_key.pem.key")?;

    let rc = unsafe {
        init_and_connect(
            client_id.as_ptr(),
            broker.as_ptr(),
            empty.as_ptr(),
            empty.as_ptr(),
            ca.as_ptr(),
            cert.as_ptr(),
            key.as_ptr(),
            0,
        )
    };
    if rc != 0 {
        let err_msg = unsafe {
            let p = last_error();
            take_cstring_and_free(p, free_cstr.clone())
        };
        if let Some(msg) = err_msg { eprintln!("Connect error: {}", msg); }
        return Ok(());
    }

    println!("Connected? {}", unsafe { is_connected() });

    unsafe {
        subscribe(CString::new("demo/topic")?.as_ptr(), 0);
        publish(CString::new("demo/topic")?.as_ptr(), CString::new("Hello from Rust")?.as_ptr(), 0, 0);
    }

    // Poll for a message
    for _ in 0..50u32 {
        let p = unsafe { next_json() };
        if !p.is_null() {
            let json = unsafe { take_cstring_and_free(p, free_cstr.clone()) };
            println!("Message: {:?}", json);
            break;
        }
        std::thread::sleep(std::time::Duration::from_millis(100));
    }

    unsafe { disconnect() };
    Ok(())
}
```

Notes
- Ensure mqttdll.dll is discoverable (same dir as the executable or in PATH).
- Exported functions use the C calling convention on Windows/amd64 (compatible with extern "C").
- Strings must be UTF-8. Use CString and CStr.
