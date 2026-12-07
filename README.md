# Win_StayAwake

A lightweight, native Windows GUI utility that prevents automatic display timeout and system sleep while enabled. It is useful during presentations, long-running tasks, and other situations where the screen needs to remain on without continuous user input.

## Features

- Automatically requests keep-awake mode on launch.
- Simple Enable and Disable buttons with a visible status indicator.
- Continues working when minimized.
- Releases its power request when disabled or closed.
- Uses native Windows APIs; no simulated mouse movements or keyboard input.
- No external Go dependencies, internet connection, registry changes, or administrator privileges normally required.

## Requirements

Windows 10 or 11 (64-bit recommended). Go is required only to compile the source, not to run the compiled executable.

## Download and usage

Download `KeepAwake.exe` from the repository's Releases section if a prebuilt binary has been published, or compile it using the instructions below.

1. Launch `KeepAwake.exe`.
2. Confirm that the status displays **ENABLED**.
3. Minimize the window if desired. The power request remains active while the application is running.
4. Click **Disable** to release the power request, or **Enable** to activate it again.
5. Close the application to release its request and exit.

## Compile from source

### Install Go

Download Go from [go.dev/dl](https://go.dev/dl/) and install the Windows version. Open a new Command Prompt and verify the installation:

```cmd
go version
```

### Build the executable

Download or clone the repository and open Command Prompt in the directory containing `main.go`. For example:

```cmd
cd C:\KeepAwake
```

Compile the application:

```cmd
go build -ldflags="-H=windowsgui -s -w" -o KeepAwake.exe main.go
```

The output file, `KeepAwake.exe`, will be created in the current directory. No `go mod init` or `go mod tidy` is necessary for this single-file build because the application uses only the Go standard library.

| Build flag | Purpose |
| --- | --- |
| `-H=windowsgui` | Builds a GUI application without an accompanying console window. |
| `-s` | Omits the symbol table and debug information. |
| `-w` | Omits DWARF debug information. |
| `-o KeepAwake.exe` | Specifies the output executable name. |

### Optional: Cross-compile from Linux or macOS

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-H=windowsgui -s -w" -o KeepAwake.exe main.go
```

## How it works

The application uses Go's `syscall` package to invoke native Win32 APIs and create a Windows GUI. The `SetThreadExecutionState` function in `kernel32.dll` manages the keep-awake request.

When enabled, it requests the following execution state:

```c
SetThreadExecutionState(ES_CONTINUOUS | ES_SYSTEM_REQUIRED | ES_DISPLAY_REQUIRED);
```

When disabled or closed, it clears the request:

```c
SetThreadExecutionState(ES_CONTINUOUS);
```

| Flag | Description |
| --- | --- |
| `ES_CONTINUOUS` | Maintains the execution state until explicitly changed. |
| `ES_SYSTEM_REQUIRED` | Requests that the system remain awake. |
| `ES_DISPLAY_REQUIRED` | Requests that the display remain on. |

The GUI thread is pinned to its operating-system thread using `runtime.LockOSThread()` because execution-state requests are thread-associated. No periodic synthetic input is required.

## Verify the power request

Open Command Prompt as administrator and run:

```cmd
powercfg /requests
```

Compare the output before enabling, while enabled, and after disabling the application. Windows may display the application's requests under the DISPLAY and SYSTEM categories. Other applications may have independent requests.

## Limitations and security considerations

- This utility prevents ordinary automatic display timeout and system sleep, subject to Windows power policies. It does not guarantee prevention of workstation locking.
- It does not override Group Policy inactivity limits, screen saver security, manual locking, or other enforced security controls.
- It does not impersonate PowerPoint, simulate user presence, change input-idle timestamps, or hide itself from endpoint monitoring.
- Keeping the display and system awake may increase battery consumption.
- The supplied executable is unsigned and may trigger Windows SmartScreen or endpoint application-control policies. Use only where permitted.
- The original executable was cross-compiled for Windows x64; runtime behavior has not been verified on a Windows machine.

## Project structure

```text
KeepAwake/
├── main.go          # Windows GUI and power-management implementation
├── README.md        # Project documentation
└── KeepAwake.exe    # Generated executable (optional release artifact)
```

## References

- [Microsoft: SetThreadExecutionState](https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-setthreadexecutionstate)
- [Microsoft: Powercfg command-line options](https://learn.microsoft.com/en-us/windows-hardware/design/device-experiences/powercfg-command-line-options)
- [Go installation documentation](https://go.dev/doc/install)

## License

No license has been specified yet. Add a LICENSE file before distributing the project under an open-source license.
