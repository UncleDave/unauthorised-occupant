# An Unauthorised Occupant: build plan

A little guy lives on the Windows desktop and has a life of his own. Most visits should be a quiet “what?”; the occasional one should earn a “GOD DAMMIT”. He can ask an apparently pointless question, go quiet for days, then use the answer for something nobody asked him to do. The character should visibly perform the act, not just announce it.

## v0.1 baseline

- [x] Portable Windows x64 tray app; no account or model required.
- [x] Animated character with speech bubbles, silent visits, and the occasional second occupant.
- [x] Unpredictable timing, a separate cooldown for bigger antics, and a fast rehearsal option.
- [x] Saved answers and delayed callbacks that survive restart.
- [x] Tiny oddities and unsolicited projects: a persistent bean, window inspections, horses, paperwork and a dreadful novel.
- [x] Real window nudges and normal close requests, armed for one window at a time; app-owned windows that open and close; opt-in surprise tabs to fixed destinations.
- [x] Reversible confiscation from the app's Bait folder and a fictional PR closure.
- [x] Optional local model for quiet actions and short multi-visit plans. No shell, browser control or access to personal files from the model.
- [x] Go unit tests and Windows cross-build. This is not a live Windows pass.

## v0.2 candidate: make him feel like he lives there

- [x] Persistent resident agendas change ordinary visits and carry multi-step projects across restarts without a model.
- [x] Targeted scenes take the character toward the window, climb or descend toward the action, and use existing tape-measure and exhibit props. Geometry is tested; live animation still needs its Windows pass.
- [x] Quiet antics retain priority. A promised callback is saved before its entrance and can resume after an interruption or restart; an effect of uncertain outcome is not automatically repeated.
- [x] Local action register and recovery hints are available from the tray, with a bounded history.
- [x] Disposable file bait is supported. GitHub is off by default and the optional flow requires confirmation for one exact disposable personal draft. Mock tests check rehearsal isolation and target revalidation; no real draft was touched.

## v0.3: first Windows feedback

- [x] Make the desktop gremlin larger and use a high-contrast face for the tray icon.
- [x] Alternate ordinary stopping spots across the monitor without losing window-specific approaches.
- [x] Put native answer buttons directly in question bubbles; add a short typed answer with a delayed local payoff and keep the tray fallback.
- [ ] Verify the new size, stopping spots, reply controls, and focus behavior on Windows.

## v0.4: mixed-DPI displays

- [x] Apply each monitor's Windows display scale to the sprite, speech bubbles, reply controls, and props.
- [x] Give the bean a larger, brighter outline and keep it inset from the taskbar on the active monitor.
- [ ] Verify on the owner's mixed display setup that the bean remains legible and native replies remain readable and clickable.

## v0.5: shenanigans on by default

- [x] Fresh profiles enable surprise tabs, office windows, window nudges, and normal Close requests. Existing profiles retain settings and can enable all four from the tray.
- [x] A surprise nudge stays on the same display and is undoable until the window moves again. Surprise closes can include eligible maximised windows and may happen while the owner is active. Full-screen, minimized, and dialog windows are excluded; no force-quit.
- [x] Close, nudge, browser, and office pranks can each be disabled. The pause, rare-prank cooldown, Bait-only file moves, and per-target consent for real GitHub PRs remain.
- [ ] Verify the preset, opt-outs, Safe Close behavior, and Undo on Windows using a disposable window.

## v0.6: finish the scene

- [x] After accepting a reply, close just the answer panel, show a brief acknowledgement, and reuse the scene's existing walk-off animation. Emergency pause still hides the resident immediately.
- [x] Hook a tape to one edge of the focused window, walk it across the visible span, reel it in, and leave from the far edge. Add a dedicated tray rehearsal.
- [ ] Verify answer exits and the measuring overlay on a real Windows desktop.

## v0.7: protected apps and bean jurisdiction

- [x] Let the owner exclude an app by focusing it and picking it from the tray. Hide scenes and props while it is active and skip window pranks. Keep the existing fullscreen guard and emergency pause.
- [x] Give the bean an actual click target without taking keyboard focus. Distinct pokes can lead to a persistent local story.
- [ ] Verify quiet mode with a borderless or windowed game and test the bean's click target on Windows.

## v0.8 candidate: room to roam

- [x] Give wrapped answer choices room for both lines and stack buttons on narrow displays.
- [x] Separate the sprite's eyes and redraw his tray icon as a tiny teal-hatted portrait.
- [ ] Verify native button wrapping and tray readability with the packaged build on Windows.

- [x] Occasionally send ordinary ambient visits to a different display. Window-specific scenes stay with their targets.
- [x] While fullscreen, allow only a silent, click-through visit on a separate display; no visit if there is no safe screen or the app is explicitly protected.
- [ ] Verify fullscreen and borderless routing, no focus change, and mixed-DPI positioning on Windows.

- [x] Measure the visible app window, not the taskbar or tray overflow. Stop if that window moves or closes.
- [ ] Recheck the tape placement through the tray on Windows at different display scales.
- [x] Rotate the distressing website rehearsal across fixed pages instead of always opening Goose.
- [x] Give the livestock answer a visible delayed payoff; the rehearsal does not consume any horses.
- [x] Offer opt-in, collision-safe Desktop evidence for the follow-up, with no writes to existing files.
- [ ] Verify the horse scene, delayed callback, and optional Desktop placement on live Windows.
- [x] Add an opt-in per-user sign-in entry for the current executable, removable from the tray.
- [ ] Verify Windows sign-in, opt-out, and moving the portable app in a live Windows pass.
- [x] Implement the bounded signed GitHub Releases feed and non-executable staging with test keys.
- [x] Implement the offline Windows replacement and backup path; cover failure and recovery with fixtures.
- [x] Add opt-in release checks and an explicit Install on quit action that never starts a download.
- [x] Add a manually triggered signing workflow that only creates test candidates and cannot publish releases.
- [ ] Provision the production signing key and verify the Windows installation, recovery and release workflow before enabling updates. See [signed updates](UPDATE-RELEASES.md).

## v0.8.1: tape and tray polish

- [x] Anchor the tape independently to the visible window edge and keep its paint surface fixed through the walk.
- [x] Stop either sprite at the scene's monitor boundary; draw an upright, close-up tray portrait at the system's small icon size.
- [ ] Verify the black flash, monitor exits, and tray recognition on a Windows desktop. See [the smoke checklist](WINDOWS-SMOKE.md#v081-measuring-seams-and-tray-recognition).

## Windows test status

The first v0.2 launch was blocked by Defender's executable reputation rule
(ASR event 1121), before any desktop checks ran. The release binary was
reproduced from source byte for byte, but that is not a security clearance.
Keep the rule in place and resume the [Windows acceptance pass](WINDOWS-SMOKE.md)
in an authorized test environment. The owner later got v0.2 running and
reported its size and movement; the full checklist still needs a Windows run on the current release.

## Done when

- [ ] Run the release on a real Windows desktop and verify tray access, movement on scaled displays, safe window close, emergency pause, file recovery and a full callback after restart.
- [ ] Verify a deliberate GitHub rehearsal, then verify the real flow only against a disposable PR chosen and authorised by the owner.
- [x] Prepare the portable v0.2 candidate and quick-start from source verified by Go tests, Windows vet and an x64 cross-build.
- [ ] Stamp a final release after the [Windows acceptance pass](WINDOWS-SMOKE.md) and authorized live GitHub check.

The checklist is the v1 finish line, not a list of every gag from the brainstorm. No arbitrary commands, force-quits, irreversible file changes, form submissions or public posting. Keep the pause and recovery controls easy to reach; keep the ongoing plots out of the way.
