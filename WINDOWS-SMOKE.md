# Interactive acceptance pass

Use the Windows x64 ZIP and a real Windows desktop. Close older copies of the
app first. No admin access is needed. Use a disposable Notepad window and use
only the generated test exhibit in Bait. Record Windows version, monitor scale
and the result of each line. Keep any unrelated work out of screenshots.

## Launch gate

**v0.2: blocked before launch on the first test PC.** File Explorer tried to
open the unsigned `Occupant.exe` from Downloads and Defender recorded
[ASR event 1121](https://learn.microsoft.com/en-us/defender-endpoint/attack-surface-reduction-windows-events)
for the [executable reputation rule](https://learn.microsoft.com/en-us/defender-endpoint/attack-surface-reduction-rules-reference#block-executable-files-from-running-unless-they-meet-a-prevalence-age-or-trusted-list-criterion). No matching malware detection
was reported. That does not establish safety, and no desktop behavior was
observed. The packaged binary was reproduced byte for byte from the release
source; that verifies provenance, not safety or approval under this policy.

If launch is blocked, stop and record the event and rule. Do not change Defender
settings or add exclusions to run this checklist. Resume on an authorized,
isolated Windows test environment with normal security controls and only
disposable data. Keep GitHub off and leave credentials out of the offline pass.
A pass there verifies behavior in that environment, not compatibility with the
original PC's policy.

## Offline pass (about five minutes)

- [ ] Extract the ZIP and open Occupant.exe. Check the tray overflow if the icon
      is not immediately visible. The first visit is occasionally deferred during
      fullscreen. Confirm the creature never takes focus or stops you clicking
      through it.
- [ ] Enable **Fast rehearsal**. Use **Do something now** to get the first
      question on a fresh profile. Answer from the tray, quit, reopen, and use
      **Play next promised callback now** twice. The second visit should recall
      the answer. Close the app during the entrance of a pending callback once,
      relaunch, and verify that it can be played once, not twice.
- [ ] On a second monitor if available, arm a nudge while a normal saved window
      is active. Wait for the creature to reach it, undo the nudge, and check
      that the window stays resized and on the same display. Test at non-100%
      display scale. Separately arm a normal close using a saved disposable
      Notepad window; it should close without force or changing another window.
- [ ] Rehearse confiscation. Open Stash and confirm the test exhibit is present.
      Restore it from the tray. Check Bait and the local action register.
- [ ] Press emergency pause during a scene. Check the character disappears,
      any still-armed window is disarmed, and resuming does not rearm it. Leave
      the app focused on a fullscreen window for a rehearsal interval; it
      should defer the visit.
- [ ] With browser stunts disabled, confirm that no surprise tab opens. Enable
      the setting, rehearse a website, then turn the setting off again.
- [ ] Rehearse a fictional PR without a token. Confirm it writes local
      paperwork and opens no GitHub tab. No live PR is needed for this pass.

## Optional real GitHub pass

- [ ] Have the owner choose and explicitly authorize a disposable personal
      private draft with the bait marker. Follow DEVELOPMENT.md to connect
      the short-lived token scoped to that single sandbox repo.
- [ ] Check the preview shows the exact draft and reason. First disarm it and
      confirm nothing happens. Then deliberately rearm and let one visit land.
      Verify the closed PR, one reason comment, unchanged branch, and local
      action record. Do not run this against a live working PR.
- [ ] Reopen or discard the disposable draft as the owner prefers and revoke
      the short-lived token after testing.
