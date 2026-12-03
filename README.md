# An Unauthorised Occupant

A small Windows tray app about the deeply inexplicable life of the little man
on your desktop. He turns up at unpredictable intervals, makes observations,
leaves paperwork, and remembers your answers for later.

**Windows 10 or 11, x64.** To build from source, install Go 1.25 or newer and run:

```powershell
go test ./...
.\Build.ps1
.\Occupant.exe
```

Open the gremlin's tray menu and try **Do something now** or **Fast rehearsal**.
See [START-HERE.txt](START-HERE.txt) for recovery controls and
[DEVELOPMENT.md](DEVELOPMENT.md) for implementation and verification details.

See the [build plan](PLAN.md) for progress and the
[Windows acceptance pass](WINDOWS-SMOKE.md) for hands-on testing.
