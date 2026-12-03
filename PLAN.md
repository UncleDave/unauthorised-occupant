# An Unauthorised Occupant: build plan

Based on [Idea opinion request](https://chatgpt.com/c/6b10c4f2-dac0-83ed-9dc1-b908d2b3c7f1).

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

## Next: make him feel like he lives there

- [ ] Give him a persistent agenda that changes what he does, rather than picking each visit in isolation. Keep at least one multi-step plot running across restarts without a model.
- [ ] Make more actions legible on screen: move toward the actual target, use props, and leave the scene in a way that fits the act.
- [ ] Give the small, quiet antics far more opportunities than the disruptive ones. Test pause, restart and interrupted scenes so promised callbacks are neither silently lost nor duplicated.
- [ ] Add a local record for consequential actions and their recovery controls. Never make the owner search the whole system for what happened.
- [ ] Let the owner use disposable bait and an explicitly enrolled personal draft PR. Keep GitHub off by default. Never target work repos, auto-discover targets, or give the model GitHub credentials. A rehearsal must not make any GitHub change.

## Done when

- [ ] Run the release on a real Windows desktop and verify tray access, movement on scaled displays, safe window close, emergency pause, file recovery and a full callback after restart.
- [ ] Verify a deliberate GitHub rehearsal, then verify the real flow only against a disposable PR chosen and authorised by the owner.
- [ ] Ship a portable build and quick-start from the verified source with a short record of what was tested.

The checklist is the v1 finish line, not a list of every gag from the brainstorm. No arbitrary commands, force-quits, irreversible file changes, form submissions or public posting. Keep the pause and recovery controls easy to reach; keep the ongoing plots out of the way.
