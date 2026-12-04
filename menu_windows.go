package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

func label(s string) string { return strings.ReplaceAll(s, "&", "&&") }
func toggle(b bool, yes, no string) string {
	if b {
		return yes
	}
	return no
}
func (a *application) menu() {
	if a.inMenu || a.busy {
		return
	}
	a.inMenu = true
	focused := a.desktopForeground()
	quietKey, quietName := a.quietIdentity(focused)
	_, protected := a.m.QuietApps[quietKey]
	p := cursorPoint()
	h, _, _ := pMenu.Call()
	if h == 0 {
		a.inMenu = false
		return
	}
	item := func(id int, s string, enabled bool) {
		flags := uintptr(0)
		if !enabled {
			flags = 1
		}
		pAppend.Call(h, flags, uintptr(id), uintptr(unsafe.Pointer(wide(label(s)))))
	}
	sep := func() { pAppend.Call(h, 0x800, 0, 0) }
	item(0, "AN UNAUTHORISED OCCUPANT", false)
	item(0, toggle(a.m.Paused, "Status: paused", toggle(a.m.Rehearsal, "Status: fast rehearsal", "Status: present, allegedly")), false)
	sep()
	live := !a.m.Paused && a.scene == nil && !a.blockedHere(focused)
	item(menuDisturb, "Do something now", live)
	item(menuRehearse, toggle(a.m.Rehearsal, "Turn rehearsal off", "Fast rehearsal (45–110 seconds)"), true)
	item(menuDeliver, "Play next promised callback now", live && (len(a.m.Queue) > 0 || a.m.Pending != nil))
	pauseLabel := toggle(a.m.Paused, "Resume", "Emergency pause")
	if a.hotkey {
		pauseLabel += "  [Ctrl+Shift+F10]"
	}
	item(menuPause, pauseLabel, true)
	if q, ok := questions[a.m.Question]; ok {
		sep()
		item(0, q.text, false)
		item(menuQuestion, "Show pending question", live)
		for i, s := range q.choices {
			item(answerBase+i, s, true)
		}
	}
	sep()
	if quietKey != "" {
		item(menuQuietApp, toggle(protected, "Allow visits in "+quietName, "Keep out of "+quietName), true)
	} else {
		item(0, "Keep out of this app (unavailable)", false)
	}
	if len(a.m.QuietApps) > 0 {
		item(menuClearQuiet, "Clear the protected app list…", true)
	}
	item(menuArmMove, "Allow one nudge of the active window", !a.m.Paused && !a.blockedHere(focused))
	item(menuArmClose, "Allow one close of the active window…", !a.m.Paused && !a.blockedHere(focused))
	item(menuCancelArm, "Disarm other windows", a.armed != nil || (a.scene != nil && a.scene.targetArm != nil && !a.scene.arrived))
	item(menuUndo, "Undo last nudge", a.undo != nil)
	if !a.m.Browser || !a.m.Office || !a.m.SurpriseNudges || !a.m.SurpriseCloses {
		item(menuEverydayPranks, "Enable all pranks (including window closes)", true)
	}
	item(menuSurpriseNudges, toggle(a.m.SurpriseNudges, "Disable surprise window nudges", "Enable surprise window nudges"), true)
	item(menuSurpriseCloses, toggle(a.m.SurpriseCloses, "Disable surprise window closes", "Enable surprise window closes"), true)
	item(menuBrowser, toggle(a.m.Browser, "Disable surprise browser tabs", "Enable surprise browser tabs"), true)
	item(menuOffice, toggle(a.m.Office, "Disable spontaneous office windows", "Enable spontaneous office windows"), true)
	sep()
	item(menuOpenOffice, "Open office documents", true)
	item(menuActionLog, "Review consequential actions", true)
	item(menuLatest, "Read latest office document", plainFile(a.m.LastAction))
	item(menuHorse, "Show remaining horses", true)
	item(menuDesktopEvidence, toggle(a.m.DesktopEvidence, "Stop leaving evidence on Desktop", "Allow occasional evidence on Desktop…"), true)
	item(menuOpenBait, "Open Bait folder", true)
	item(menuOpenStash, "Open Stash folder", true)
	item(menuRecover, "Return all confiscated files", len(items(a.data, "Stash")) > 0)
	sep()
	_, named := a.m.Answers["department"]
	item(menuTryQuestion, "Rehearse: name a department", live && a.m.Question == "" && !named)
	item(menuRehearseBean, "Rehearse: install a bean", live && !a.m.Bean)
	measureTarget, canMeasure := a.measurementWindow(focused)
	item(menuTryMeasure, "Rehearse: measure the active window", live && canMeasure)
	item(menuTryMemo, "Rehearse: incident report", live)
	item(menuTryFile, "Rehearse: confiscate an exhibit", live)
	item(menuTryPR, "Rehearse: close a fictional PR", live)
	if _, ok := gitConfig(); ok {
		item(menuGitHubArm, "Arm one disposable GitHub draft…", !a.githubBusy && a.githubArmed == nil && !a.m.Rehearsal && !a.m.Paused)
		item(menuGitHubDisarm, "Disarm GitHub prank", a.githubBusy || a.githubArmed != nil)
	}
	item(menuTryHorse, "Rehearse: no horses present", live)
	item(menuTryWebsite, "Rehearse: a distressing website", live && a.m.Browser)
	sep()
	startup, startupErr := startupRegistered()
	switch {
	case startupErr != nil:
		item(0, "Start with Windows (unavailable)", false)
	case startup:
		item(menuStartWithWindows, "Remove start-at-sign-in entry", true)
	default:
		item(menuStartWithWindows, "Start with Windows", true)
	}
	a.addUpdateMenu(item, sep)
	item(menuExit, "Evict occupant (quit)", true)
	pSetFG.Call(a.host)
	choice, _, _ := pMenuTrack.Call(h, 0x102, coord(p.X), coord(p.Y), 0, a.host, 0)
	pPost.Call(a.host, 0, 0, 0)
	pTray.Call(3, uintptr(unsafe.Pointer(a.notify())))
	pMenuDestroy.Call(h)
	a.inMenu = false
	if choice >= answerBase && choice < answerBase+3 {
		if a.m.answer(int(choice)-answerBase, time.Now(), a.rand) {
			a.replySaved()
			if live {
				a.play(Event{Kind: "speak", Text: "I have recorded your statement."}, false, nil)
			}
		}
		return
	}
	switch choice {
	case menuQuestion:
		if q, ok := questions[a.m.Question]; ok {
			a.play(Event{Kind: "ask", Text: q.text}, false, nil)
		}
	case menuQuietApp:
		if quietKey != "" && a.m.toggleQuietApp(quietKey, quietName) {
			if !protected {
				a.finishScene()
				if a.armed != nil && a.quiet(a.armed.H) {
					a.armed = nil
				}
			}
			a.positionBean()
			a.persist()
		} else if quietKey != "" {
			a.alert("The protected app list is full.")
		}
	case menuClearQuiet:
		if messageBox(a.host, appName, "Forget all protected apps? Full-screen suppression will still apply.", 0x00000124) == 6 {
			a.m.QuietApps = nil
			a.persist()
		}
	case menuRehearseBean:
		if live {
			a.play(Event{Kind: "bean", Text: "This corner is structurally unsound."}, false, nil)
		}
	case menuTryMeasure:
		if live && canMeasure && measureTarget.stillInPlace() && !a.m.Paused && a.scene == nil && !a.blockedHere(measureTarget.hwnd) {
			m := monitorChoiceOf(measureTarget.hwnd)
			a.lastTapeRemark = tapeRemark(a.lastTapeRemark, a.rand.Intn)
			a.playOn(Event{Kind: "measure", Text: a.lastTapeRemark}, false, nil, m, false, measureTarget)
		}
	case menuTryQuestion:
		if _, named := a.m.Answers["department"]; live && a.m.Question == "" && !named && !a.blockedHere(a.desktopForeground()) {
			a.m.Question = "department"
			a.persist()
			a.play(Event{Kind: "ask", Text: questions["department"].text}, false, nil)
		}
	case menuDisturb:
		a.disturb(false, false)
	case menuDeliver:
		a.disturb(true, false)
	case menuPause:
		a.pause(!a.m.Paused)
	case menuRehearse:
		a.m.Rehearsal = !a.m.Rehearsal
		if a.m.Rehearsal {
			a.cancelGitHub()
		}
		a.m.Next = time.Now().Add(interval(a.rand, a.m.Rehearsal))
		a.persist()
	case menuEverydayPranks:
		a.m.enableEverydayPranks()
		a.persist()
	case menuSurpriseNudges:
		a.m.SurpriseNudges = !a.m.SurpriseNudges
		a.persist()
	case menuSurpriseCloses:
		a.m.SurpriseCloses = !a.m.SurpriseCloses
		a.persist()
	case menuBrowser:
		a.m.Browser = !a.m.Browser
		a.persist()
	case menuOffice:
		a.m.Office = !a.m.Office
		a.persist()
	case menuArmMove:
		a.armWindow(focused, false)
	case menuArmClose:
		a.armWindow(focused, true)
	case menuCancelArm:
		a.armed = nil
		if a.scene != nil && a.scene.targetArm != nil && !a.scene.arrived {
			a.finishScene()
		}
	case menuUndo:
		a.undoMove()
	case menuOpenBait, menuOpenStash, menuOpenOffice:
		d := "Office"
		if choice == menuOpenBait {
			d = "Bait"
		} else if choice == menuOpenStash {
			d = "Stash"
		}
		root, err := openDesk(a.data, d)
		if err == nil {
			root.Close()
			err = shellOpen(filepath.Join(a.data, d))
		}
		if err != nil {
			a.alert(err.Error())
		}
	case menuLatest:
		name := a.m.LastAction
		if !plainFile(name) {
			return
		}
		root, err := openDesk(a.data, "Office")
		if err != nil {
			a.alert(err.Error())
			return
		}
		defer root.Close()
		st, e := root.Lstat(name)
		if e != nil || !st.Mode().IsRegular() || st.Size() > 256<<10 {
			a.alert("That document isn't available.")
			return
		}
		bytes, err := root.ReadFile(name)
		if err != nil {
			a.alert(err.Error())
			return
		}
		a.showMemo(name, string(bytes), true, false)
	case menuActionLog:
		memo, err := actionSummary(a.data)
		if err != nil {
			a.alert("The action register is unavailable.")
			return
		}
		a.showMemo("Register of consequential actions", memo, true, false)
	case menuHorse:
		a.showHorse(true)
	case menuDesktopEvidence:
		if a.m.DesktopEvidence || messageBox(a.host, appName, "Allow rare, new Occupant text files directly on your Windows Desktop? Existing files won't be changed. If your Desktop is synced, these files may sync too.", 0x00000124) == 6 {
			a.m.DesktopEvidence = !a.m.DesktopEvidence
			a.persist()
		}
	case menuRecover:
		var failed []string
		for _, n := range items(a.data, "Stash") {
			if recoverFile(a.data, n) != nil {
				failed = append(failed, n)
			}
		}
		if len(failed) > 0 {
			a.audit("File recovery", "Some files stayed in Stash; recovery did not overwrite.", "Check for matching names in Bait.")
			a.alert("Some files stayed in Stash. Nothing was overwritten. Check for matching names in Bait.\r\n\r\n" + strings.Join(failed, "\r\n"))
		} else if live {
			a.audit("File recovery", "Moved exhibits back into Bait.", "")
			a.play(Event{Kind: "speak", Text: "You may collect your possessions. Your alibi remains on file."}, false, nil)
		}
	case menuTryMemo:
		a.play(Event{Kind: "memo", Arg: "incident", Text: "I brought documents. I do not have authority to show you the other documents."}, false, nil)
	case menuTryFile:
		a.play(Event{Kind: "file", Text: "I am removing this on the advice of a horse."}, false, nil)
	case menuGitHubArm:
		a.checkGitHubBait()
	case menuGitHubDisarm:
		a.cancelGitHub()
	case menuTryPR:
		a.play(Event{Kind: "pr", Text: "The code is fine. I object to the circumstances under which it was written."}, false, nil)
	case menuTryHorse:
		if live {
			a.play(Event{Kind: "horse", Arg: horsePreview}, false, nil)
		}
	case menuTryWebsite:
		a.play(pickWebsiteRehearsal(a.rand, a.m.LastWebsite), false, nil)
	case menuStartWithWindows:
		if startupErr == nil {
			if err := setStartup(!startup); err != nil {
				a.alert("Could not change startup: " + err.Error())
			} else if !startup {
				a.alert("Added this copy for your next Windows sign-in. Keep it in this folder, and use the tray to remove the entry if you move or uninstall it.")
			} else {
				a.alert("Removed the Windows sign-in entry. He's still running for now.")
			}
		}
	case menuUpdateChecks:
		a.m.UpdateChecks = !a.m.UpdateChecks
		if a.m.UpdateChecks {
			a.checkForRelease()
		}
		a.persist()
	case menuUpdateCheck:
		a.checkForRelease()
	case menuInstallOnQuit:
		a.installOnQuit()
	case menuExit:
		pDestroy.Call(a.host)
	}
}
func (a *application) alert(s string) {
	a.busy = true
	defer func() { a.busy = false }()
	messageBox(a.host, appName, s, 0x40)
}

func (a *application) armWindow(h uintptr, close bool) {
	if a.busy || a.m.Paused || h == 0 || h == a.host || h == a.memo || h == a.sprite || h == a.bean || h == a.secondary || h == a.reply || a.blockedHere(h) || yes(pZoomed, h) || yes(pIconic, h) {
		a.alert("Focus a normal, non-maximised window first. Full-screen and maximised windows aren't eligible.")
		return
	}
	c := cls(h)
	name := title(h)
	p := pid(h)
	if c == "" || p == 0 || name == "" || p == uint32(os.Getpid()) || c == "Shell_TrayWnd" || c == "Shell_SecondaryTrayWnd" || c == "Progman" || c == "WorkerW" || c == "#32768" || c == "#32770" || c == "Windows.UI.Core.CoreWindow" {
		a.alert("That window is not eligible. Try a disposable Notepad window.")
		return
	}
	if close {
		a.busy = true
		ok := messageBox(a.host, appName, "Allow the occupant to send a normal Close request to just this window?\r\n\r\n"+name+"\r\n\r\nSave first. The target app decides how it handles unsaved changes. This permission expires in 10 minutes.", 0x00000124)
		a.busy = false
		if ok != 6 || a.m.Paused {
			return
		}
	}
	now := time.Now()
	lo, hi := 35*time.Second, 175*time.Second
	if a.m.Rehearsal {
		lo, hi = 6*time.Second, 18*time.Second
	}
	a.armed = &arm{h, p, c, name, now.Add(between(a.rand, lo, hi)), now.Add(10 * time.Minute), close}
	pSetFG.Call(h)
	if a.scene == nil && !close {
		a.play(Event{Kind: "speak", Text: "I have noted the dimensions."}, false, nil)
	}
}
func (a *application) applyArm(x *arm) {
	if x == nil || !x.valid() || time.Now().After(x.Expires) || foreground() != x.H || a.blockedHere(x.H) || yes(pZoomed, x.H) {
		a.currentText = "I no longer have jurisdiction."
		return
	}
	if x.Close {
		if ok, _, _ := pPost.Call(x.H, wmClose, 0, 0); ok == 0 {
			a.currentText = "It has declined to be evicted."
		} else {
			a.audit("Window close", "Sent a normal close request to the armed window.", "The target app handles saving and reopening.")
		}
		return
	}
	old, ok := winRect(x.H)
	if !ok {
		a.currentText = "It has become remarkably difficult to measure."
		return
	}
	work := monitorOf(x.H).Work
	delta := int32(1)
	if a.rand.Intn(4) == 0 {
		delta = 64
	}
	nx := old.L - delta
	if nx < work.L-8 {
		nx = old.L + delta
	}
	if nx+old.w() > work.R+8 {
		nx = old.L - 1
	}
	if nx == old.L {
		return
	}
	if r, _, _ := pPosition.Call(x.H, 0, coord(nx), coord(old.T), 0, 0, noSize|noZ|noActivate|asyncPos); r != 0 {
		a.audit("Window nudge", "Windows accepted a move request.", "Undo last nudge.")
		a.undo = &moved{Target: *x, Before: old, After: rect{nx, old.T, nx + old.w(), old.B}}
	} else {
		a.currentText = "It resisted. That will go in the minutes."
	}
}
func (a *application) undoMove() {
	v := a.undo
	if v == nil {
		return
	}
	a.undo = nil
	cur, ok := winRect(v.Target.H)
	if !v.Target.valid() || !ok || cur != v.After {
		a.alert("Window identity or position changed. Undo left the window alone.")
		return
	}
	if ok, _, _ := pPosition.Call(v.Target.H, 0, coord(v.Before.L), coord(v.Before.T), 0, 0, noSize|noZ|noActivate|asyncPos); ok != 0 {
		a.audit("Window nudge", "Windows accepted the undo request.", "")
	}
}
