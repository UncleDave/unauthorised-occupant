package main

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

const appName = "An Unauthorised Occupant"

var app *application
var wndCallback = syscall.NewCallback(windowProc)
var names = [6]string{"Occupant.Dispatch.v1", "Occupant.Sprite.v1", "Occupant.Office.v1", "Occupant.Bean.v1", "Occupant.SecondSprite.v1", "Occupant.Reply.v1"}

const (
	dispatcher = 0
	sprite     = 1
	office     = 2
	bean       = 3
	second     = 4
	replyClass = 5
)
const (
	coreTimer = 1
	animTimer = 2
)
const (
	menuDisturb = 100 + iota
	menuRehearse
	menuDeliver
	menuPause
	menuQuestion
	menuArmMove
	menuArmClose
	menuCancelArm
	menuUndo
	menuEverydayPranks
	menuSurpriseNudges
	menuSurpriseCloses
	menuBrowser
	menuOffice
	menuLatest
	menuHorse
	menuOpenBait
	menuOpenStash
	menuRecover
	menuOpenOffice
	menuTryMemo
	menuTryFile
	menuTryPR
	menuTryWebsite
	menuTryHorse
	menuDesktopEvidence
	menuTryQuestion
	menuTryMeasure
	menuRehearseBean
	menuQuietApp
	menuClearQuiet
	menuActionLog
	menuGitHubArm
	menuGitHubDisarm
	menuStartWithWindows
	menuUpdateChecks
	menuUpdateCheck
	menuInstallOnQuit
	menuExit
)
const answerBase = 200

type arm struct {
	H            uintptr
	P            uint32
	Class, Title string
	Due, Expires time.Time
	Close        bool
}

func (a *arm) valid() bool {
	return a != nil && a.H != 0 && yes(pIsWindow, a.H) && yes(pVisible, a.H) && !yes(pIconic, a.H) && a.P != 0 && a.P == pid(a.H) && a.Class == cls(a.H) && a.Title == title(a.H)
}

type moved struct {
	Target        arm
	Before, After rect
}
type scene struct {
	event                    Event
	display                  displayChoice
	fullscreenVisit          bool
	started                  time.Time
	work                     rect
	scale                    uiScale
	actorX                   int32
	left                     bool
	target                   point
	from                     int32
	arrived                  bool
	guard                    bool
	targetArm                *arm
	nudgeFrom                rect
	answeredAt               time.Time
	tape                     *tapeWalk
	measurement              measurementTarget
	tapeAnchor               int32
	tapeVisible, bubbleBelow bool
}

type application struct {
	update                                                           updateState
	quietCache                                                       quietLookup
	dpiProbe, replyFont                                              uintptr
	probeBounds                                                      rect
	beanBox                                                          replyLayout
	beanScale                                                        uiScale
	m                                                                Memory
	reply, replyEdit                                                 uintptr
	replyID, replyHint                                               string
	replyFooter                                                      int32
	nextStop                                                         int
	hadStop                                                          bool
	data                                                             string
	rand                                                             *rand.Rand
	instance, host, sprite, secondary, bean, memo, edit, ticon       uintptr
	restartMsg                                                       uint32
	hotkey, moveHotkey, inMenu, busy, showBubble, hiding, tallOffice bool
	scene                                                            *scene
	frame, horseGait                                                 int
	currentText, style, hat                                          string
	visualWidth, visualHeight                                        int32
	armed                                                            *arm
	undo                                                             *moved
	screenFG, measureFG                                              uintptr
	measureTime                                                      time.Time
	measurePID                                                       uint32
	trayOK                                                           bool
	trayNext, screenTryNext                                          time.Time
	githubArmed                                                      *liveGitHub
	githubResults                                                    chan gitHubReply
	githubCancel                                                     context.CancelFunc
	githubBusy                                                       bool
	brainBusy                                                        bool
	aiResult                                                         chan generatedPlan
}

func main() {
	runtime.LockOSThread()
	if p := win(user32, "SetProcessDpiAwarenessContext"); p.Find() == nil {
		p.Call(^uintptr(3))
	}
	config, err := os.UserConfigDir()
	if err != nil {
		messageBox(0, appName, err.Error(), 0x10)
		return
	}
	data := homeData(config)
	handle, _, e := pMutex.Call(0, 0, uintptr(unsafe.Pointer(wide("Local\\UnauthorisedOccupant.Tray.v1"))))
	if handle == 0 {
		messageBox(0, appName, e.Error(), 0x10)
		return
	}
	defer pCloseHandle.Call(handle)
	if e == syscall.ERROR_ALREADY_EXISTS {
		messageBox(0, appName, "Already in residence. Look under the tray's hidden icons.", 0x40)
		return
	}
	if err = os.MkdirAll(data, 0700); err == nil {
		err = initDesk(data)
	}
	if err != nil {
		messageBox(0, appName, err.Error(), 0x10)
		return
	}
	m, err := loadMemory(data)
	if err != nil {
		messageBox(0, appName, err.Error(), 0x10)
		return
	}
	instance, _, _ := pModule.Call(0)
	app = &application{m: m, data: data, rand: rand.New(rand.NewSource(time.Now().UnixNano())), instance: instance, hat: m.LastName, aiResult: make(chan generatedPlan, 1), githubResults: make(chan gitHubReply, 1)}
	if err = app.initWindows(); err != nil {
		messageBox(0, appName, err.Error(), 0x10)
		return
	}
	defer func() {
		pTray.Call(2, uintptr(unsafe.Pointer(app.notify())))
		if app.ticon != 0 {
			pDestroyIcon.Call(app.ticon)
		}
	}()
	app.addTray()
	h, _, _ := pRegHot.Call(app.host, 1, 0x4006, 0x79)
	app.hotkey = h != 0
	h, _, _ = pRegHot.Call(app.host, 2, 0x4006, 0x7a)
	app.moveHotkey = h != 0
	pSetTimer.Call(app.host, coreTimer, 500, 0)
	if app.m.Next.IsZero() || app.m.Next.Before(time.Now()) {
		app.m.Next = time.Now().Add(between(app.rand, 20*time.Second, 90*time.Second))
		app.persist()
	}
	if !app.m.Paused && !app.blockedHere(app.desktopForeground()) {
		app.play(Event{Kind: "speak", Text: "I have taken up a small amount of space."}, false, nil)
	}

	var msg message
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if app.replyEdit != 0 && msg.HWND == app.replyEdit && msg.Message == 0x0100 {
			switch msg.WParam {
			case 13:
				app.submitReply()
				continue
			case 27:
				app.finishScene()
				continue
			}
		}
		pTranslate.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func (a *application) initWindows() error {
	cursor, _, _ := pLoadCursor.Call(0, 32512)
	icon, _, _ := pLoadIcon.Call(0, 32512)
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), Proc: wndCallback, Instance: a.instance, Icon: icon, Cursor: cursor}
	for i, n := range names {
		wc.Name = wide(n)
		wc.Background = 0
		if i == office {
			wc.Background = 6
		}
		r, _, err := pRegister.Call(uintptr(unsafe.Pointer(&wc)))
		if r == 0 {
			return fmt.Errorf("register %s: %v", n, err)
		}
	}
	h, _, err := pCreate.Call(exTool, uintptr(unsafe.Pointer(wide(names[dispatcher]))), uintptr(unsafe.Pointer(wide(appName))), wsPopup, 0, 0, 1, 1, 0, 0, a.instance, 0)
	if h == 0 {
		return err
	}
	a.host = h
	// Hidden monitor probe. Failure only disables per-monitor scaling.
	a.dpiProbe, _, _ = pCreate.Call(exTool|exNoActivate, uintptr(unsafe.Pointer(wide(names[dispatcher]))), uintptr(unsafe.Pointer(wide(""))), wsPopup, 0, 0, 1, 1, 0, 0, a.instance, 0)
	v, _, _ := pRegMsg.Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	a.restartMsg = uint32(v)
	a.ticon = a.makeIcon()
	for _, i := range []int{sprite, bean, second} {
		style := uintptr(exTool | exLayer | exTop | exNoActivate)
		if i != bean {
			style |= exTransparent
		}
		h, _, err = pCreate.Call(style, uintptr(unsafe.Pointer(wide(names[i]))), uintptr(unsafe.Pointer(wide(""))), wsPopup, 0, 0, 80, 68, 0, 0, a.instance, 0)
		if h == 0 {
			return err
		}
		if ok, _, e := pLayer.Call(h, transKey, 0, 1); ok == 0 {
			return fmt.Errorf("overlay transparency: %v", e)
		}
		switch i {
		case sprite:
			a.sprite = h
		case bean:
			a.bean = h
		case second:
			a.secondary = h
		}
	}
	a.positionBean()
	return nil
}
func (a *application) makeIcon() uintptr {
	var and [128]byte
	for i := range and {
		and[i] = 255
	}
	var pix [1024]uint32
	for y := range 32 {
		for x := range 32 {
			c, ok := trayPixel(x, y)
			if !ok {
				continue
			}
			yy := 31 - y
			and[yy*4+x/8] &= ^byte(0x80 >> uint(x%8))
			pix[yy*32+x] = 0xff000000 | ((c & 255) << 16) | (c & 0xff00) | ((c >> 16) & 255)
		}
	}
	h, _, _ := pCreateIcon.Call(a.instance, 32, 32, 1, 32, uintptr(unsafe.Pointer(&and[0])), uintptr(unsafe.Pointer(&pix[0])))
	return h
}
func (a *application) notify() *notifyIcon {
	n := &notifyIcon{Size: uint32(unsafe.Sizeof(notifyIcon{})), HWND: a.host, ID: 1, Flags: 1 | 2 | 4, Callback: wmTray, Icon: a.ticon}
	if n.Icon == 0 {
		n.Icon, _, _ = pLoadIcon.Call(0, 32512)
	}
	s := appName
	if a.m.Paused {
		s += " (paused)"
	} else if a.m.Question != "" {
		s += " (question pending)"
	}
	copy(n.Tip[:], utf16.Encode([]rune(s)))
	return n
}
func (a *application) addTray() {
	r, _, _ := pTray.Call(0, uintptr(unsafe.Pointer(a.notify())))
	a.trayOK = r != 0
	a.trayNext = time.Now().Add(4 * time.Second)
}
func (a *application) persist() {
	if err := saveMemory(a.data, a.m); err != nil {
		a.m.Paused = true
		a.currentText = "State could not be saved. Further mischief has been suspended."
		pTray.Call(1, uintptr(unsafe.Pointer(a.notify())))
	}
}
func windowProc(h uintptr, msg uint32, w, l uintptr) uintptr {
	a := app
	if a == nil {
		r, _, _ := pDef.Call(h, uintptr(msg), w, l)
		return r
	}
	if a.host != 0 && h == a.host {
		switch msg {
		case wmTray:
			switch uint32(l) & 0xffff {
			case wmRUp, wmLUp, wmContext:
				a.menu()
			}
			return 0
		case wmTimer:
			switch w {
			case coreTimer:
				a.tick()
			case animTimer:
				a.animate()
			}
			return 0
		case wmHotkey:
			if w == 1 {
				a.pause(!a.m.Paused)
			} else if w == 2 {
				a.armWindow(foreground(), false)
			}
			return 0
		case wmEndSession:
			if w != 0 {
				a.finishScene()
				a.cancelGitHub()
				a.persist()
			}
			return 0
		case wmDestroy:
			a.cancelGitHub()
			a.finishScene()
			pKillTimer.Call(h, coreTimer)
			pKillTimer.Call(h, animTimer)
			pUnregHot.Call(h, 1)
			pUnregHot.Call(h, 2)
			a.persist()
			pQuit.Call(0)
			return 0
		}
		if a.restartMsg != 0 && msg == a.restartMsg {
			a.addTray()
			return 0
		}
	}
	if h == a.sprite || h == a.secondary || h == a.bean {
		switch msg {
		case wmLUp:
			if h == a.bean {
				a.pokeBean()
				return 0
			}
		case wmPaint:
			a.paint(h)
			return 0
		case wmErase, wmMouseActivate:
			if msg == wmMouseActivate {
				return 3
			}
			return 1
		}
	}
	if h == a.reply && h != 0 {
		switch msg {
		case wmPaint:
			a.paintReply()
			return 0
		case wmErase:
			return 1
		case 0x0111: // WM_COMMAND, sent by the native reply controls.
			if l != 0 && w>>16 == 0 {
				switch w & 0xffff {
				case 401, 402, 403:
					a.chooseReply(int(w&0xffff) - 401)
				case 404:
					a.submitReply()
				}
			}
			return 0
		case wmClose:
			a.finishScene()
			return 0
		}
	}
	if h == a.memo && h != 0 {
		if msg == wmSize || msg == wmFit {
			var r rect
			pGetClient.Call(h, uintptr(unsafe.Pointer(&r)))
			if a.edit != 0 {
				pPosition.Call(a.edit, 0, 14, 14, coord(max(1, r.w()-28)), coord(max(1, r.h()-28)), noZ)
			}
			return 0
		}
		if msg == wmDestroy {
			a.memo = 0
			a.edit = 0
			a.tallOffice = false
			return 0
		}
	}
	r, _, _ := pDef.Call(h, uintptr(msg), w, l)
	return r
}
func (a *application) pause(p bool) {
	a.m.Paused = p
	if p {
		a.armed = nil
		a.cancelGitHub()
		a.finishScene()
		pShow.Call(a.bean, swHide)
	} else {
		a.positionBean()
		a.m.Next = time.Now().Add(between(a.rand, 10*time.Second, 40*time.Second))
		if !a.blockedHere(a.desktopForeground()) {
			a.play(Event{Kind: "speak", Text: "I was not consulted about the interval."}, false, nil)
		}
	}
	a.persist()
	pTray.Call(1, uintptr(unsafe.Pointer(a.notify())))
}
func (a *application) tick() {
	a.updateTick()
	if !a.trayOK && time.Now().After(a.trayNext) {
		a.addTray()
	}
	if a.inMenu || a.busy {
		return
	}
	if a.m.Paused {
		a.handleGitHubReply()
		return
	}
	now := time.Now()
	f := a.desktopForeground()
	covered, fullscreen := fullscreenBounds(f)
	quiet := a.quiet(f)
	blocked := fullscreen || quiet
	if blocked {
		pShow.Call(a.bean, swHide)
	} else if a.m.Bean {
		a.positionBean()
	}
	if a.scene != nil || quiet || idle() > 4*60*1000 {
		return
	}
	if fullscreen {
		a.fullscreenVisit(now, f, covered)
		return
	}
	if a.handleGitHubReply() {
		return
	}
	if a.githubArmed != nil {
		if now.After(a.githubArmed.expiry) {
			a.githubArmed = nil
		}
		if a.githubArmed != nil && !a.githubArmed.due.After(now) {
			a.play(Event{Kind: "github-close", Text: "The board has reached a decision."}, true, nil)
			return
		}
	}
	select {
	case plan := <-a.aiResult:
		a.brainBusy = false
		if plan.Event.Kind != "" {
			if len(a.m.Queue)+len(plan.Future) <= 8 && len(plan.Future) > 0 {
				a.m.Queue = append(a.m.Queue, plan.Future...)
				a.persist()
			}
			a.play(plan.Event, true, nil)
			return
		}
	default:
	}
	if a.armed != nil {
		x := a.armed
		if now.After(x.Expires) || !x.valid() {
			a.armed = nil
		}
		if a.armed != nil && !x.Due.After(now) && f == x.H && !yes(pZoomed, x.H) {
			a.armed = nil
			e := Event{Kind: "nudge", Text: "There. That's better."}
			if x.Close {
				e = Event{Kind: "close", Text: "This window has been deemed surplus."}
			}
			a.play(e, true, x)
			return
		}
	}
	if now.Before(a.m.Next) {
		return
	}
	a.disturb(false, true)
}
func (a *application) disturb(skip, automatic bool) {
	if a.m.Paused || a.scene != nil || a.blockedHere(a.desktopForeground()) {
		return
	}
	now := time.Now()
	e := a.m.claim(now, a.rand, skip)
	a.m.Next = now.Add(interval(a.rand, a.m.Rehearsal))
	a.persist()
	pTray.Call(1, uintptr(unsafe.Pointer(a.notify())))
	if automatic && e.Kind == "speak" && e.At.IsZero() && !a.brainBusy && a.rand.Intn(3) == 0 {
		if cfg, ok := localConfig(); ok {
			a.brainBusy = true
			rehearsal := a.m.Rehearsal
			go func() { a.aiResult <- modelPlan(cfg, e, rehearsal) }()
			return
		}
	}
	if e.Kind == "surpriseNudge" || e.Kind == "surpriseClose" {
		a.playSurpriseWindow(e, automatic)
		return
	}
	a.play(e, automatic, nil)
}

// Opening our tray menu temporarily foregrounds the hidden dispatcher.
// Keep the user's last real focused window as the monitor anchor.
func (a *application) desktopForeground() uintptr {
	fg := foreground()
	switch fg {
	case 0, a.host, a.reply, a.dpiProbe, a.bean, a.sprite, a.secondary:
		if a.screenFG != 0 && yes(pIsWindow, a.screenFG) {
			return a.screenFG
		}
		return 0
	}
	a.rememberMeasurementWindow(fg)
	a.screenFG = fg
	return fg
}

func (a *application) positionBean() {
	if a.bean == 0 {
		return
	}
	fg := a.desktopForeground()
	if !a.m.Bean || a.m.Paused || a.blockedHere(fg) {
		pShow.Call(a.bean, swHide)
		return
	}
	m := monitorOf(fg)
	scale := a.scaleFor(m)
	box := beanPosition(m.Work.R, m.Work.B, scale)
	if box != a.beanBox || scale != a.beanScale {
		a.beanBox, a.beanScale = box, scale
		pPosition.Call(a.bean, ^uintptr(0), coord(box.x), coord(box.y), coord(box.width), coord(box.height), noActivate)
		pInvalidate.Call(a.bean, 0, 0)
	}
	if !yes(pVisible, a.bean) {
		pShow.Call(a.bean, swNoActivate)
	}
}
func (a *application) play(e Event, guard bool, target *arm) {
	if a.m.Paused || a.scene != nil {
		return
	}
	fg := a.desktopForeground()
	if a.blockedHere(fg) {
		return
	}
	m := displayChoice{info: monitorOf(fg)}
	var measurement measurementTarget
	if e.Kind == "measure" {
		if window, ok := a.measurementWindow(fg); ok {
			measurement = window
			m.info = monitorOf(window.hwnd)
		}
	}
	if guard && target == nil && e.Arg != "bean-poke" && canRoam(e.Kind) && a.rand.Intn(3) == 0 {
		if other, ok := a.otherDisplay(fg, rect{}); ok {
			m = other
		}
	}
	a.playOn(e, guard, target, m, false, measurement)
}

func (a *application) playOn(e Event, guard bool, target *arm, display displayChoice, fullscreen bool, measurement measurementTarget) {
	m := display.info
	r, scale := m.Work, a.scaleFor(m)
	d := scale.px
	left := a.rand.Intn(2) == 0
	last := -1
	if a.hadStop {
		last = a.nextStop
	}
	stop := variedStop(a.rand.Intn(len(stopZones)), last)
	dx, dy := desktopStop(r.w(), r.h(), stop)
	end := point{r.L + dx, r.T + dy}
	if e.Arg == "bean-poke" {
		end = point{r.R - d(156), r.B - d(102)}
		left = false
	}
	if target == nil && e.Kind != "peek" && e.Kind != "measure" && e.Kind != "closeMemo" {
		a.nextStop, a.hadStop = stop, true
	}
	if e.Kind == "peek" {
		end.X = r.R - d(76)
		left = false
	}
	var tape *tapeWalk
	if e.Kind == "measure" && measurement.hwnd != 0 {
		walk, y, ok := placeTapeWalk(measurement.bounds.box(), r.box(), scale)
		if ok {
			end = point{walk.start, y}
			tape, left = &walk, true
		}
	}
	if target != nil {
		if b, ok := winRect(target.H); ok {
			end = point{b.R - d(41), b.T + d(19)}
			left = b.L+b.w()/2 < r.L+r.w()/2
		}
	}
	if e.Kind == "closeMemo" && a.memo != 0 {
		if b, ok := winRect(a.memo); ok {
			end = point{b.R - d(43), b.T + d(29)}
		}
	}
	if tape == nil {
		end.X = max(r.L+d(8), min(end.X, r.R-d(102)))
		end.Y = max(r.T+min(d(160), r.h()/2), min(end.Y, r.B-d(96)))
	}
	from := r.L - d(110)
	if !left {
		from = r.R + d(60)
	}
	a.scene = &scene{event: e, display: display, fullscreenVisit: fullscreen, started: time.Now(), work: r, scale: scale, left: left, target: end, from: from, guard: guard, targetArm: target, tape: tape, measurement: measurement}
	a.showBubble = false
	a.hiding = false
	a.currentText = e.Text
	if e.Kind == "horse" {
		answer := ""
		if e.Arg == horseWitness {
			answer = a.m.Answers["livestock"]
		}
		a.currentText = horsePremise(answer)
	}
	a.style = e.Kind
	a.frame = 0
	a.animate()
	if a.scene != nil {
		pSetTimer.Call(a.host, animTimer, 33, 0)
	}
}
func (a *application) finishScene() {
	a.closeReply()
	a.scene = nil
	pKillTimer.Call(a.host, animTimer)
	pShow.Call(a.sprite, swHide)
	pShow.Call(a.secondary, swHide)
}
func smooth(f float64) float64         { return f * f * (3 - 2*f) }
func lerp(a, b int32, f float64) int32 { return a + int32(float64(b-a)*f) }
func (a *application) animate() {
	s := a.scene
	if s == nil {
		return
	}
	fg := a.desktopForeground()
	covered, fullscreen := fullscreenBounds(fg)
	if a.m.Paused || a.quiet(fg) || !s.monitorStillSafe(fg, covered, fullscreen) {
		a.finishScene()
		return
	}
	if s.tape != nil && !s.measurement.stillInPlace() {
		a.finishScene()
		return
	}
	if !s.arrived && (s.event.Kind == "surpriseNudge" || s.event.Kind == "surpriseClose") &&
		(s.targetArm == nil || foreground() != s.targetArm.H) {
		a.finishScene()
		return
	}
	d := s.scale.px
	t := time.Since(s.started).Seconds()
	enter := 1.13
	hold := 1.4
	if s.event.Text != "" {
		hold = 6.9
	}
	if s.event.Kind == "ask" {
		hold = 18
		if a.replyEdit != 0 && foreground() == a.reply {
			hold = 60
		}
		if !s.answeredAt.IsZero() {
			hold = answeredQuestionHold(enter, s.answeredAt.Sub(s.started).Seconds())
		}
	}
	if s.event.Kind == "chase" {
		hold = 0.07
	}
	if s.event.Kind == "horse" {
		hold = horseHold
	}
	if s.event.Kind == "measure" || s.event.Kind == "peek" {
		hold = 2.1
	}
	if s.tape != nil {
		hold = s.tape.duration() + .25
		if a.currentText != "" {
			hold += 2.4
		}
	}
	if t > enter+hold+1.05 {
		a.finishScene()
		return
	}
	x, y := s.target.X, s.target.Y
	bob := int32(0)
	walking := t < enter || t > enter+hold
	if t < enter {
		pos := sceneRoute(routePoint{float64(s.from), float64(s.work.B - d(100))}, routePoint{float64(x), float64(y)}, t/enter)
		x, y = int32(pos.x), int32(pos.y)
		bob = int32(math.Abs(math.Sin(t*21)) * float64(d(5)))
	} else if t > enter+hold {
		if s.tape != nil {
			x = s.tape.end
		}
		out := s.work.L - d(110)
		if s.left {
			out = s.work.R + d(60)
		}
		if s.event.Kind == "peek" {
			out = s.work.R + d(65)
		}
		pos := sceneRoute(routePoint{float64(x), float64(y)}, routePoint{float64(out), float64(s.work.B - d(100))}, (t-enter-hold)/1.05)
		x, y = int32(pos.x), int32(pos.y)
		bob = int32(math.Abs(math.Sin(t*22)) * float64(d(5)))
	}
	s.tapeVisible = false
	var anchor int32
	if s.tape != nil && t >= enter && t <= enter+hold {
		x, anchor, s.tapeVisible, walking = s.tape.frame(t - enter)
	}
	if t >= enter && !s.arrived {
		s.arrived = true
		if !s.fullscreenVisit {
			a.execute(s)
		}
	}
	if s.event.Kind == "horse" && s.arrived {
		a.animateHorse(s, t-enter)
	}
	answerable := s.arrived && t < enter+hold && s.event.Kind == "ask" && a.m.Question != ""
	if answerable && a.reply == 0 && a.replyID == "" {
		a.openReply(s)
	} else if !answerable && a.reply != 0 {
		a.closeReply()
	}
	a.showBubble = s.arrived && t < enter+hold && a.currentText != "" && a.reply == 0 && !s.tapeVisible
	if walking {
		a.frame = int(t*14) % 4
	} else {
		a.frame = 4 + int(t*4)%2
	}
	a.hiding = s.event.Kind == "peek" && s.arrived && !walking
	w := d(105)
	h := d(91)
	if a.showBubble {
		w = min(d(416), s.work.w())
		h = d(184)
	}
	px := x
	if a.showBubble {
		px = max(s.work.L, min(x-d(20), s.work.R-w))
	} else if s.tapeVisible {
		px = min(anchor, x)
		w = min(s.work.R-px, x-px+d(105))
		s.tapeAnchor = s.scale.units(anchor-px) + 57
	}
	s.actorX = s.scale.units(x-px) + 8
	py := y - h + d(83) - bob
	s.bubbleBelow = a.showBubble && py < s.work.T
	if s.bubbleBelow {
		py = y - d(2) - bob
	}
	// Entry/exit coordinates may lie on a neighboring screen. Hide that
	// portion of a roaming path rather than ever drawing across a seam.
	if s.display.handle != 0 && !s.display.info.Bounds.box().contains((rect{px, py, px + w, py + h}).box()) {
		pShow.Call(a.sprite, swHide)
		return
	}
	a.visualWidth = w
	a.visualHeight = h
	pPosition.Call(a.sprite, ^uintptr(0), coord(px), coord(py), coord(w), coord(h), noActivate)
	if !yes(pVisible, a.sprite) {
		pShow.Call(a.sprite, swNoActivate)
	}
	pInvalidate.Call(a.sprite, 0, 0)
	if s.event.Kind == "chase" {
		dx := d(105)
		if s.left {
			dx = -d(105)
		}
		pPosition.Call(a.secondary, ^uintptr(0), coord(x+dx), coord(y-d(15)), coord(d(105)), coord(d(91)), noActivate)
		if !yes(pVisible, a.secondary) {
			pShow.Call(a.secondary, swNoActivate)
		}
		pInvalidate.Call(a.secondary, 0, 0)
	}
}
func (a *application) execute(s *scene) {
	if a.m.Paused || a.blockedHere(a.desktopForeground()) {
		return
	}
	e := s.event
	if a.m.startClaim(e) {
		a.persist()
		if a.m.Paused {
			return
		}
	}
	switch e.Kind {
	case "ask":
		if s.answeredAt.IsZero() {
			a.currentText = e.Text
		}
	case "bean":
		a.m.Bean = true
		a.positionBean()
		a.persist()
	case "hat":
		if e.Arg != "" {
			a.hat = e.Arg
			a.m.LastName = e.Arg
			a.persist()
		} else {
			a.hat = "rust"
		}
	case "github-close":
		a.runGitHubBait()
	case "surpriseNudge", "surpriseClose":
		a.applySurpriseWindow(s)
	case "nudge", "close":
		a.applyArm(s.targetArm)
	case "browser":
		if dest, ok := websites[e.Arg]; ok && a.m.Browser {
			if err := shellOpen(dest); err != nil {
				a.currentText = "The browser refused to discuss it."
				a.audit("Browser tab", "Windows did not accept the request.", "")
			} else {
				a.m.LastWebsite = e.Arg
				a.persist()
				a.audit("Browser tab", "Asked Windows to open a fixed public page.", "Close that tab in the browser.")
			}

		} else {
			a.currentText = "The borders are closed. For now."
		}
	case "file":
		ns := items(a.data, "Bait")
		if len(ns) == 0 {
			a.currentText = "The evidence locker was aggravatingly empty."
			return
		}
		n := ns[a.rand.Intn(len(ns))]
		if err := confiscate(a.data, n); err != nil {
			a.audit("File confiscation", "Could not complete the move. Check Bait and Stash.", "Return all confiscated files.")
			a.currentText = "I couldn't get it through Customs."
			return
		}
		a.audit("File confiscation", "Moved one exhibit from Bait to Stash.", "Return all confiscated files.")
		a.m.Queue = append(a.m.Queue, Event{Kind: "speak", Text: "Recovery terms have changed. The ransom is now zero.", At: time.Now().Add(callbackDelay(a.rand, a.m.Rehearsal))})
		a.persist()
	case "memo":
		if e.Arg == "model-office" {
			a.writeOffice("UNSOLICITED_MINUTES.txt", "UNSOLICITED MINUTES\r\n\r\n"+e.Text+"\r\n")
			a.currentText = "A document has been produced without witnesses."
			break
		}
		name, body := a.m.document(e)
		a.writeOffice(name, body)
	case "novel":
		a.m.Chapter++
		j := a.m.Chapter
		var b strings.Builder
		b.WriteString("THE SECOND SKY\r\nAn employment dispute in several chapters\r\n\r\n")
		for i := 0; i < j && i < 100; i++ {
			if i < len(novel) {
				b.WriteString(novel[i])
			} else {
				fmt.Fprintf(&b, "Chapter %d. This chapter is absent owing to administrative delay.", i+1)
			}
			b.WriteString("\r\n\r\n")
		}
		a.writeOffice(fmt.Sprintf("THE_SECOND_SKY_%03d.txt", j), b.String())
	case "horse":
		if a.m.bookHorse(e) {
			a.persist()
		}
	case "speak":
		if e.Arg == horsePrinter {
			a.leavePrinterReport()
		}
	case "pr":
		a.m.PRClosed = true
		a.writeOffice("PR-004-CLOSED.txt", "LOCAL PULL REQUEST OFFICE (FICTIONAL)\r\n\r\n#004: Fix persistent background dissatisfaction\r\nStatus: CLOSED\r\n\r\nThe code is fine. I object to the circumstances under which it was written.\r\n")
	case "closeMemo":
		if a.memo != 0 {
			pPost.Call(a.memo, wmClose, 0, 0)
		} else {
			a.currentText = "I had prepared to evict a window. It appears to have fled."
		}
	}
}
func (a *application) audit(action, result, recovery string) {
	if err := appendAction(a.data, actionRecord{At: time.Now(), Action: action, Result: result, Recovery: recovery}); err != nil {
		a.currentText = "The action register is unavailable."
	}
}
func (a *application) writeOffice(name, body string) {
	n, err := createDatedDocument(a.data, name, body)
	if err != nil {
		a.currentText = "The documents have jammed at the border."
		return
	}
	a.m.LastAction = n
	a.audit("Office document", n+" was created.", "Open office documents.")
	a.persist()
	if a.m.Office {
		a.showMemo(n, body, false, false)
	}
}
func (a *application) showHorse(activate bool) {
	a.showMemo("Department of Livestock", fmt.Sprintf("REMAINING HORSES\r\n\r\n                %02d\r\n\r\nThis number is provisional.", a.m.Horses), activate, true)
}
func (a *application) showMemo(title, body string, activate, horse bool) {
	if a.memo != 0 {
		pDestroy.Call(a.memo)
	}
	r := monitorOf(foreground()).Work
	w, h := int32(560), int32(320)
	if horse {
		w, h = 280, 205
	}
	w = min(w, r.w()-22)
	h = min(h, r.h()-22)
	x, y := r.L+(r.w()-w)/2, r.T+(r.h()-h)/2
	hwnd, _, _ := pCreate.Call(exTool, uintptr(unsafe.Pointer(wide(names[office]))), uintptr(unsafe.Pointer(wide(title))), wsOverlapped, coord(x), coord(y), coord(w), coord(h), 0, 0, a.instance, 0)
	if hwnd == 0 {
		return
	}
	a.memo = hwnd
	a.tallOffice = horse
	a.edit, _, _ = pCreate.Call(0, uintptr(unsafe.Pointer(wide("EDIT"))), uintptr(unsafe.Pointer(wide(body))), 0x50210844, 14, 14, coord(w-40), coord(h-55), hwnd, 0, a.instance, 0)
	if a.edit != 0 {
		font, _, _ := pStock.Call(17)
		pSend.Call(a.edit, 0x0030, font, 1)
	}
	pPost.Call(hwnd, wmFit, 0, 0)
	sw := uintptr(swNoActivate)
	if activate {
		sw = swShow
	}
	pShow.Call(hwnd, sw)
}
