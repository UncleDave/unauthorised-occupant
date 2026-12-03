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
  path escapes, non-overwriting documents, prank defaults and browser opt-out, and strict
  limits on model-generated plans.
- The x86-64 build cross-compiles on Linux. No live Windows desktop was
  available for this release. Tray icon placement, rendering, global hotkey
  registration, and movement against a real Windows window still need a smoke
  test on Windows itself. The optional local model pathway has validator tests;
  it was not run against a live model server.
- See Microsoft's reference for the [Win32 notification area](https://learn.microsoft.com/en-us/windows/win32/shell/notification-area)
  and [layered window transparency](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setlayeredwindowattributes).

## v0.2: resident projects and interruptions

The occupant carries one project at a time: an investigation into the other
occupant, a planning dispute, or a livestock inconsistency. Projects bias some
small visits between their scheduled scenes. Their position, like a claimed
callback, is saved locally. If a promised scene is interrupted before the
point of action, it starts again on a later visit. The app records the start
of a consequential attempt before making it rather than retrying an ambiguous
effect after a crash. It cannot guarantee that an effect completed if the
process was killed at precisely that point.

The tray's **Review consequential actions** opens the local record of recent
window requests, office writes, browser requests, confiscations and recoveries,
and optional GitHub outcomes. It does not record window titles, URLs, credentials,
or the private story queue. It retains the latest 60 entries.

## Optional: one disposable GitHub draft

This is disabled in an ordinary launch. The rehearsal PR menu remains fictional
and never contacts GitHub. Do not enrol a working PR or use a work credential.
For the live path you need a personal, private, non-fork repository and a draft
PR you created from a branch in that same repo. Make it empty of anything you'd
want to keep, put `[occupant-bait] ` at the start of the title, and do not assign
or request a reviewer. GitHub plan requirements for private draft PRs apply.
Use a short-lived fine-grained token scoped to only that sandbox repository, with
Pull requests: write. Do not paste the token into chat, screenshots or a command
history. The app reads it from the process environment and never persists it.
See [GitHub's token guide](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens).

On a Windows PowerShell with a safe secret-entry environment:

```powershell
$env:OCCUPANT_GITHUB_PR = 'your-login/your-sandbox#123'
$env:OCCUPANT_GITHUB_TOKEN = Read-Host 'Fine-grained test token' -MaskInput
Start-Process .\Occupant.exe
Remove-Item Env:OCCUPANT_GITHUB_TOKEN
Remove-Item Env:OCCUPANT_GITHUB_PR
```

`Read-Host -MaskInput` requires PowerShell 7.2+. On an older PowerShell use your
usual secure way of passing a process environment secret or leave GitHub off.

Turn off fast rehearsal and choose **Arm one disposable GitHub draft**. It first
checks eligibility without writing anything. Read the exact repo, PR and reason
in the confirmation. Only an explicit yes authorizes one attempt, on that one
PR; it expires in ten minutes or on quit, pause, rehearsal, or disarm. The app
re-checks the PR's identity, title, head and eligibility before requesting a close.
Only after GitHub confirms the close does it try to post the displayed reason.
Neither step is retried automatically. If you pause during an in-flight call,
the app cancels its request but GitHub might already have accepted it. Check the
PR and the action register. No branch is deleted.

The optional local model cannot select or invoke the GitHub path. No GitHub
credentials, repo information or PR titles are supplied to it.

## v0.2 verification

The Go race-enabled suite covers state migration, agenda continuity,
interrupted entrances, route geometry, local action logging, and mock GitHub
requests including dry-run isolation and target revalidation. Windows API calls,
multimonitor interaction, and a real disposable GitHub draft still need the
[interactive acceptance pass](WINDOWS-SMOKE.md).
