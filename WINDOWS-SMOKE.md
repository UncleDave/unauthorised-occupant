# Interactive acceptance pass

Use the Windows x64 ZIP and a real Windows desktop. Close older copies of the
app first. No admin access is needed. Use a disposable Notepad window and use
only the generated test exhibit in Bait. Record Windows version, monitor scale
and the result of each line. Keep any unrelated work out of screenshots.

## Launch gate

**v0.2: first launch attempt was blocked.** File Explorer tried to
open the unsigned `Occupant.exe` from Downloads and Defender recorded
[ASR event 1121](https://learn.microsoft.com/en-us/defender-endpoint/attack-surface-reduction-windows-events)
for the [executable reputation rule](https://learn.microsoft.com/en-us/defender-endpoint/attack-surface-reduction-rules-reference#block-executable-files-from-running-unless-they-meet-a-prevalence-age-or-trusted-list-criterion). No matching malware detection
was reported. That does not establish safety. The owner later observed a
successful v0.2 launch and gave feedback on size and placement. The packaged binary was reproduced byte for byte from the release
source; that verifies provenance, not safety or approval under this policy.

If launch is blocked, stop and record the event and rule. Do not change Defender
settings or add exclusions to run this checklist. Resume on an authorized,
isolated Windows test environment with normal security controls and only
disposable data. Keep GitHub off and leave credentials out of the offline pass.
A pass there verifies behavior in that environment, not compatibility with the
original PC's policy.

## v0.7 protected apps and bean pass

- [ ] Focus a disposable non-fullscreen app, open the tray, and choose **Keep
      out of <app.exe>**. Check the bean hides, the tray won't trigger a new
      scene, and a pending prank cannot touch that app. Switch to a different
      executable and confirm normal behavior returns. Restart and confirm
      protection persists. Use **Allow visits in <app.exe>** to remove it.
- [ ] Try **Rehearse: install a bean** if one isn't present. Click the bean and
      verify the resident reacts without moving keyboard focus. Click just
      outside the bean and confirm the underlying window gets the click.
      Leave at least eight seconds and finish each scene before clicking again.

## v0.6 scene pass

- [ ] Answer a choice in the bubble, then a short typed question. The answer
      controls should disappear, but the resident should briefly acknowledge
      the reply and then scuttle off in one continuous scene. Repeat with a
      tray choice during the entrance. Check that pause still stops immediately.
- [ ] Focus a wide, ordinary test window and choose **Rehearse: measure the
      active window**. Verify that the hook stays at the first edge, the
      tape extends as he walks to the other edge, and retracts before he
      leaves. Confirm nothing about the window changes and repeat at high DPI.
      Repeat from tray overflow with a non-maximised browser window, including
      when the tray is on another display. Both tape endpoints should track the
      app window, not the taskbar. Move or minimise the window mid-walk and
      confirm the tape disappears.

## v0.5 defaults and window behavior

- [ ] In a fresh test profile, confirm browser, office, nudges, and closes are
      on. On upgrade, verify saved browser/office settings are preserved and
      both new window switches are off. Disable surprise window moves and
      closes for the main offline acceptance pass.
- [ ] In a disposable session, turn all four off and use **Enable all pranks
      (including window closes)**. Verify the four switches survive restart
      without changing pause, rehearsal, or any pending question.
- [ ] In a disposable session with no valuable work, use fast rehearsal and
      leave a saved test window in the foreground. Listen for a surprise
      nudge or normal Close. Check the tray log, Undo behavior, skip on focus
      change, and that eligible maximised windows can close but are not
      nudged. Full-screen apps and dialogs are excluded. Test closes separately
      from nudges so one cannot interrupt the other.

## v0.4 mixed-display pass

- [ ] On displays set to different Windows scaling percentages, focus a window
      on each in turn. The bean, if present, should follow that monitor's lower
      right work area and remain recognizable. It should still be click-through.
- [ ] Trigger a question on each monitor. Compare the gremlin, speech, text
      field, and button sizing. Focus a different monitor during an active
      visit: the current scene should stay put, and the next should use the
      new monitor. Check ordinary speech and the edges of both work areas.

## v0.3 usability pass

- [ ] Compare the character and the face badge in the system tray at normal
      size. The character should remain click-through.
- [ ] Trigger a few ordinary visits after each has finished. Check that the
      stopping spot changes without clipping the sprite or bubble.
- [ ] Answer a multiple-choice question directly in its bubble. Let another time
      out and reopen it using **Show pending question** in the tray.
- [ ] With no question already pending, use **Rehearse: name a department**.
      The bubble should not take focus when it appears. Click its text box and
      file a short reply. Check Enter as well on a disposable profile. Use
      **Play next promised callback now** after restart to verify the payoff.

## Offline pass (about five minutes)

- [ ] Extract the ZIP and open Occupant.exe. Check the tray overflow if the icon
      is not immediately visible. The first visit is occasionally deferred during
      fullscreen. Confirm the creature never takes focus or stops you clicking
      through it.
- [ ] Enable **Fast rehearsal**. Use **Do something now** to get the first
      question on a fresh profile. Answer in the bubble, quit, reopen, and use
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
      the app focused on a fullscreen window with only one monitor; all visits
      should be deferred.
- [ ] With two displays (ideally different DPI, one left of or above primary),
      turn on **Fast rehearsal** and watch several intervals. With a normal
      window focused, some ambient visits should go to the other screen. With a
      harmless test app in exclusive or borderless fullscreen, expect only
      occasional silent walk-bys on the other screen. Confirm no taskbar flash,
      focus change, question, sound, opening, nudge, or close. Try changing
      which screen is fullscreen mid-visit and unplugging the visit display;
      the sprite should disappear without wandering onto the game display.
      Explicit **Keep out of** should still stop visits on both screens.
- [ ] Explicitly disable the browser setting for the offline pass. Check that
      website rehearsal is unavailable. To verify the browser prank separately,
      enable the setting and rehearse a fixed public page, then turn it off.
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

## Start with Windows

- [ ] On a fresh Windows profile, launch from a stable local path containing a
      space. Confirm no startup entry is created until you choose **Start with
      Windows**. Sign out and back in; one instance should appear.
- [ ] Turn it off using **Remove start-at-sign-in entry**. Sign out and back in;
      it should not appear. Move the portable copy and verify enabling from the
      new folder starts the new copy. Do not change Defender or startup policy
      if Windows rejects the executable.

## Livestock witness and Desktop evidence

- [ ] Run **Rehearse: no horses present** with a normal window in focus.
      Check that a horse passes while the resident is talking, then the
      line changes. It must not steal focus or take clicks. Check that the
      horse register doesn't change and that pause hides both actors.
- [ ] Answer the livestock question and use **Play next promised callback
      now** after restart. Check that he reuses the answer. Play the follow-up
      with Desktop evidence off and verify no Desktop file is written.
- [ ] Repeat on a disposable profile with **Allow occasional evidence on
      Desktop** on. The follow-up should leave one OCCUPANT text file on the
      Windows Desktop, without changing an existing file of the same name.
      Remove the generated file manually and turn the option off afterwards.

## v0.8 questions and tray portrait

- [ ] At 100%, 125%, 150% and 200% display scaling, try the goose question.
      Confirm the entire **Only on probation** label shows on its button and
      is clickable. On a narrow work area the three choices stack; if the
      panel cannot fit, use the same question from the tray. Check the typed
      reply still accepts Enter and leaves its footer readable.
- [ ] Check the actual-size tray portrait on light and dark taskbars, including
      overflow. On an ordinary visit the two eyes should read separately at
      normal scale; confirm blink, silhouette and click-through still work.


## v0.8.1 measuring, seams, and tray recognition

- [ ] Rehearse measuring a normal window at 100% and mixed DPI. The hook
      starts at the left edge, stays there during extension, and reels into
      the case at the far end. Watch the space just to his right for flashes.
      Repeat on a maximized window where he cannot stand outside the frame.
- [ ] Watch both sides of the seam as he leaves an ordinary visit and as he
      leaves a chase; neither character should take steps on the other screen.
      Check both a display left of primary and one right of primary if possible.
- [ ] Check the larger face in the tray at its actual size. The wide hat brim
      should read above the two eyes against both light and dark taskbars.
