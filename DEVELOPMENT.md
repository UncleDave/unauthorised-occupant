# An Unauthorised Occupant

A portable Win32 tray resident. The sprite, hat variations, speech bubble,
bean, office windows and tray icon are drawn locally. The app doesn't need
a network connection for its normal operation.

## Build and tests

Install Go 1.25 or newer. From this directory in PowerShell:

```powershell
go test ./...
.\Build.ps1
```

The build script writes an x86-64 Windows GUI executable to the current
directory. There are no third-party Go modules.

### Implementation

- `brain.go`: varied visit intervals, a recent-events filter, separate cooldown
  for louder events, persistent questions and callback plots. Built-in content
  is named and typed; it can't execute scripts.
- `main_windows.go`, `render_windows.go`, `menu_windows.go`: Win32 tray
  and layered overlay, scheduler, scenes, local office windows, one-window
  permissions and undo. Overlay windows are click-through and don't activate.
- `vault.go`: app-owned Office, Bait, and Stash; paths are bounded, output
  names are exclusive, and a copy is flushed before the source is removed.
  An interruption may leave two copies. Copy only expendable test data into
  Bait; timestamps, alternate streams, and other metadata are not preserved.
- `model.go`: optional loopback-only idea generator. No personal data is sent
  in requests. The model may suggest a quiet visible beat and up to two later
  safe beats. It cannot issue commands, touch personal data, use the browser,
  move or close windows, or access the file vault. Failed, late or invalid
  replies fall back to built-in behaviour.

### Try an optional local model

Start the local server with a model your machine can run. In PowerShell, from
the extracted ZIP directory:

```powershell
$env:OCCUPANT_LOCAL_MODEL = "exact-model-name"
$env:OCCUPANT_LOCAL_SERVER = "ollama"  # or "lmstudio"
Start-Process .\Occupant.exe
```

The default is Ollama on 127.0.0.1:11434; LM Studio uses 127.0.0.1:1234.
The app sends a generic fiction prompt to the selected service's
`/v1/chat/completions` endpoint when eligible. Do not select a model that the
local server proxies to a cloud service if you want it entirely local. Remove
the environment variable and restart the app to return to the offline brain.

### Verification status

- Automated tests: scheduler, persistent callback timing and answer memory,
  corrupt-state recovery, file confiscation and restoration collisions,
  path escapes, non-overwriting documents, default browser opt-in, and strict
  limits on model-generated plans.
- The x86-64 build cross-compiles on Linux. No live Windows desktop was
  available for this release. Tray icon placement, rendering, global hotkey
  registration, and movement against a real Windows window still need a smoke
  test on Windows itself. The optional local model pathway has validator tests;
  it was not run against a live model server.
- See Microsoft's reference for the [Win32 notification area](https://learn.microsoft.com/en-us/windows/win32/shell/notification-area)
  and [layered window transparency](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setlayeredwindowattributes).
