Using mqttdll.dll from C# (.NET on Windows)

Overview
- This guide shows how to call the DLL via P/Invoke.
- All strings expected by the DLL are UTF-8 (char*). Prefer .NET 5+ where UTF-8 marshaling is built-in.
- Any char* returned by the DLL must be freed by calling MQTT_FreeCString.

P/Invoke signatures (.NET 5+)
- For .NET 5+ or .NET Core 3.1+, you can marshal UTF-8 strings using UnmanagedType.LPUTF8Str and convert returned IntPtr to string via Marshal.PtrToStringUTF8.

```c#
using System;
using System.Runtime.InteropServices;
using System.Text;

internal static class MqttDll
{
    private const string DllName = "mqttdll"; // resolves to mqttdll.dll

    [DllImport(DllName, CallingConvention = CallingConvention.Cdecl)]
    public static extern int MQTT_IsConnected();

    [DllImport(DllName, CallingConvention = CallingConvention.Cdecl)]
    public static extern int MQTT_Subscribe(
        [MarshalAs(UnmanagedType.LPUTF8Str)] string topic,
        int qos);

    [DllImport(DllName, CallingConvention = CallingConvention.Cdecl)]
    public static extern int MQTT_Publish(
        [MarshalAs(UnmanagedType.LPUTF8Str)] string topic,
        [MarshalAs(UnmanagedType.LPUTF8Str)] string payload,
        int qos,
        int retained);

    [DllImport(DllName, CallingConvention = CallingConvention.Cdecl)]
    public static extern IntPtr MQTT_GetNextMessageJSON();

    [DllImport(DllName, CallingConvention = CallingConvention.Cdecl)]
    public static extern void MQTT_Disconnect();

    [DllImport(DllName, CallingConvention = CallingConvention.Cdecl)]
    public static extern IntPtr MQTT_LastError();

    [DllImport(DllName, CallingConvention = CallingConvention.Cdecl)]
    public static extern void MQTT_FreeCString(IntPtr s);

    [DllImport(DllName, CallingConvention = CallingConvention.Cdecl)]
    public static extern int MQTT_InitAndConnect(
        [MarshalAs(UnmanagedType.LPUTF8Str)] string clientId,
        [MarshalAs(UnmanagedType.LPUTF8Str)] string brokerUrl,
        [MarshalAs(UnmanagedType.LPUTF8Str)] string username,
        [MarshalAs(UnmanagedType.LPUTF8Str)] string password,
        [MarshalAs(UnmanagedType.LPUTF8Str)] string caFile,
        [MarshalAs(UnmanagedType.LPUTF8Str)] string certFile,
        [MarshalAs(UnmanagedType.LPUTF8Str)] string keyFile,
        int insecureSkipVerify);
}

static string? Utf8FromPtrAndFree(IntPtr p)
{
    if (p == IntPtr.Zero) return null;
    try { return Marshal.PtrToStringUTF8(p); }
    finally { MqttDll.MQTT_FreeCString(p); }
}

Example usage

class Program
{
    static void Main()
    {
        // Ensure mqttdll.dll is in the same folder as the .exe or in PATH
        int rc = MqttDll.MQTT_InitAndConnect(
            clientId: "csharp-client",
            brokerUrl: "ssl://your-broker:8883",
            username: "",
            password: "",
            caFile: "root_certificate.pem",
            certFile: "device_certificate.pem.crt",
            keyFile: "private_key.pem.key",
            insecureSkipVerify: 0);
        if (rc != 0)
        {
            Console.Error.WriteLine("Connect error: " + Utf8FromPtrAndFree(MqttDll.MQTT_LastError()));
            return;
        }

        Console.WriteLine("Connected? " + MqttDll.MQTT_IsConnected());

        MqttDll.MQTT_Subscribe("demo/topic", 0);
        MqttDll.MQTT_Publish("demo/topic", "Hello from C#", 0, 0);

        // Poll a message for up to ~5 seconds
        for (int i = 0; i < 50; i++)
        {
            IntPtr jsonPtr = MqttDll.MQTT_GetNextMessageJSON();
            if (jsonPtr != IntPtr.Zero)
            {
                string? json = Utf8FromPtrAndFree(jsonPtr);
                Console.WriteLine("Message: " + json);
                break;
            }
            System.Threading.Thread.Sleep(100);
        }

        MqttDll.MQTT_Disconnect();
    }
}
```

Notes
- CallingConvention is Cdecl for Go c-shared exports on Windows/amd64.
- On older .NET Framework (no LPUTF8Str), you can pass UTF-8 by allocating unmanaged UTF-8 buffers (Encoding.UTF8.GetBytes + Marshal.AllocHGlobal) and free them yourself. For returned strings, use Marshal.PtrToStringAnsi only if you know messages are ASCII; otherwise prefer PtrToStringUTF8 available in .NET Core/5+.
- Place mqttdll.dll next to your .exe or in a directory listed in PATH.
