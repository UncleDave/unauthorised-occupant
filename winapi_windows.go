package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
)

func wide(s string) *uint16                                   { p, _ := syscall.UTF16PtrFromString(s); return p }
func win(lib *syscall.LazyDLL, name string) *syscall.LazyProc { return lib.NewProc(name) }

var (
	pTextLength   = win(user32, "GetWindowTextLengthW")
	pDef          = win(user32, "DefWindowProcW")
	pCreate       = win(user32, "CreateWindowExW")
	pDestroy      = win(user32, "DestroyWindow")
	pShow         = win(user32, "ShowWindow")
	pRegister     = win(user32, "RegisterClassExW")
	pGetMessage   = win(user32, "GetMessageW")
	pTranslate    = win(user32, "TranslateMessage")
	pDispatch     = win(user32, "DispatchMessageW")
	pPost         = win(user32, "PostMessageW")
	pQuit         = win(user32, "PostQuitMessage")
	pModule       = win(kernel32, "GetModuleHandleW")
	pMutex        = win(kernel32, "CreateMutexW")
	pCloseHandle  = win(kernel32, "CloseHandle")
	pTicks        = win(kernel32, "GetTickCount")
	pLastInput    = win(user32, "GetLastInputInfo")
	pTray         = win(shell32, "Shell_NotifyIconW")
	pPosition     = win(user32, "SetWindowPos")
	pLayer        = win(user32, "SetLayeredWindowAttributes")
	pSetTimer     = win(user32, "SetTimer")
	pKillTimer    = win(user32, "KillTimer")
	pGetFG        = win(user32, "GetForegroundWindow")
	pSetFG        = win(user32, "SetForegroundWindow")
	pGetCursor    = win(user32, "GetCursorPos")
	pGetRect      = win(user32, "GetWindowRect")
	pGetClient    = win(user32, "GetClientRect")
	pGetPID       = win(user32, "GetWindowThreadProcessId")
	pVisible      = win(user32, "IsWindowVisible")
	pIsWindow     = win(user32, "IsWindow")
	pIconic       = win(user32, "IsIconic")
	pZoomed       = win(user32, "IsZoomed")
	pGetText      = win(user32, "GetWindowTextW")
	pSetText      = win(user32, "SetWindowTextW")
	pGetClass     = win(user32, "GetClassNameW")
	pDesktop      = win(user32, "GetDesktopWindow")
	pMonitor      = win(user32, "MonitorFromWindow")
	pMonitorPoint = win(user32, "MonitorFromPoint")
	pMonitorInfo  = win(user32, "GetMonitorInfoW")
	pDwm          = win(dwmapi, "DwmGetWindowAttribute")
	pMenu         = win(user32, "CreatePopupMenu")
	pAppend       = win(user32, "AppendMenuW")
	pMenuTrack    = win(user32, "TrackPopupMenu")
	pMenuDestroy  = win(user32, "DestroyMenu")
	pMsgBox       = win(user32, "MessageBoxW")
	pSend         = win(user32, "SendMessageW")
	pRegMsg       = win(user32, "RegisterWindowMessageW")
	pRegHot       = win(user32, "RegisterHotKey")
	pUnregHot     = win(user32, "UnregisterHotKey")
	pLoadCursor   = win(user32, "LoadCursorW")
	pLoadIcon     = win(user32, "LoadIconW")
	pIconIndirect = win(user32, "CreateIconIndirect")
	pSysMetrics   = win(user32, "GetSystemMetrics")
	pDestroyIcon  = win(user32, "DestroyIcon")
	pBegin        = win(user32, "BeginPaint")
	pEnd          = win(user32, "EndPaint")
	pInvalidate   = win(user32, "InvalidateRect")
	pUpdateWindow = win(user32, "UpdateWindow")
	pFill         = win(user32, "FillRect")
	pDraw         = win(user32, "DrawTextW")
	pShell        = win(shell32, "ShellExecuteW")
	pBrush        = win(gdi32, "CreateSolidBrush")
	pDel          = win(gdi32, "DeleteObject")
	pSelect       = win(gdi32, "SelectObject")
	pStock        = win(gdi32, "GetStockObject")
	pRound        = win(gdi32, "RoundRect")
	pBk           = win(gdi32, "SetBkMode")
	pColor        = win(gdi32, "SetTextColor")
	pFont         = win(gdi32, "CreateFontW")
	pDC           = win(gdi32, "CreateCompatibleDC")
	pBitmap       = win(gdi32, "CreateCompatibleBitmap")
	pDIBSection   = win(gdi32, "CreateDIBSection")
	pMaskBitmap   = win(gdi32, "CreateBitmap")
	pDelDC        = win(gdi32, "DeleteDC")
	pBlt          = win(gdi32, "BitBlt")
)

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }

func (r rect) w() int32 { return r.R - r.L }
func (r rect) h() int32 { return r.B - r.T }

type message struct {
	HWND           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	P              point
	Private        uint32
}
type wndClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	IconSmall                          uintptr
}
type notifyIcon struct {
	Size                uint32
	HWND                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Timeout             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	BalloonIcon         uintptr
}
type paintStruct struct {
	DC                 uintptr
	Erase              int32
	Rect               rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type monitorInfo struct {
	Size         uint32
	Bounds, Work rect
	Flags        uint32
}
type inputInfo struct{ Size, Tick uint32 }

const (
	wmDestroy       = 0x0002
	wmSize          = 0x0005
	wmClose         = 0x0010
	wmEndSession    = 0x0016
	wmPaint         = 0x000f
	wmErase         = 0x0014
	wmMouseActivate = 0x0021
	wmTimer         = 0x0113
	wmHotkey        = 0x0312
	wmLUp           = 0x0202
	wmRUp           = 0x0205
	wmContext       = 0x007b
	wmApp           = 0x8000
	wmTray          = wmApp + 17
	wmFit           = wmApp + 18
	wsPopup         = 0x80000000
	wsOverlapped    = 0x00cf0000
	exTool          = 0x80
	exLayer         = 0x80000
	exTransparent   = 0x20
	exTop           = 0x8
	exNoActivate    = 0x08000000
	swHide          = 0
	swShow          = 5
	swNoActivate    = 4
	noSize          = 1
	noMove          = 2
	noZ             = 4
	noActivate      = 0x10
	asyncPos        = 0x4000
)

func coord(i int32) uintptr { return uintptr(i) }
func winRect(h uintptr) (rect, bool) {
	var r rect
	ok, _, _ := pGetRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return r, ok != 0 && r.w() > 0 && r.h() > 0
}
func cursorPoint() point              { var p point; pGetCursor.Call(uintptr(unsafe.Pointer(&p))); return p }
func monitorOf(h uintptr) monitorInfo { return monitorChoiceOf(h).info }

func monitorChoiceOf(h uintptr) displayChoice {
	var m uintptr
	if h != 0 {
		m, _, _ = pMonitor.Call(h, 2)
	} else {
		p := cursorPoint()
		packed := uint64(uint32(p.X)) | uint64(uint32(p.Y))<<32
		m, _, _ = pMonitorPoint.Call(uintptr(packed), 2)
	}
	if info, ok := readMonitor(m); ok {
		return displayChoice{m, info}
	}
	return displayChoice{info: monitorInfo{Bounds: rect{0, 0, 1024, 768}, Work: rect{0, 0, 1024, 720}}}
}
func readMonitor(h uintptr) (monitorInfo, bool) {
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ := pMonitorInfo.Call(h, uintptr(unsafe.Pointer(&info)))
	return info, ok != 0
}

func foreground() uintptr { h, _, _ := pGetFG.Call(); return h }
func title(h uintptr) string {
	var b [260]uint16
	pGetText.Call(h, uintptr(unsafe.Pointer(&b[0])), 260)
	return syscall.UTF16ToString(b[:])
}
func cls(h uintptr) string {
	var b [128]uint16
	pGetClass.Call(h, uintptr(unsafe.Pointer(&b[0])), 128)
	return syscall.UTF16ToString(b[:])
}
func pid(h uintptr) uint32                    { var p uint32; pGetPID.Call(h, uintptr(unsafe.Pointer(&p))); return p }
func yes(p *syscall.LazyProc, h uintptr) bool { x, _, _ := p.Call(h); return x != 0 }
func fullScreen(h uintptr) bool {
	_, ok := fullscreenBounds(h)
	return ok
}
func fullscreenBounds(h uintptr) (rect, bool) {
	if h == 0 || !yes(pVisible, h) {
		return rect{}, false
	}
	c := cls(h)
	if c == "Progman" || c == "WorkerW" || c == "Shell_TrayWnd" || c == "Shell_SecondaryTrayWnd" {
		return rect{}, false
	}
	r, ok := visibleWindowRect(h)
	if !ok {
		return rect{}, false
	}
	b := monitorOf(h).Bounds
	return r, r.L <= b.L+1 && r.T <= b.T+1 && r.R >= b.R-1 && r.B >= b.B-1
}

// Extended frame bounds exclude the otherwise invisible resize border.
func visibleWindowRect(h uintptr) (rect, bool) {
	var r rect
	if pDwm.Find() == nil {
		hr, _, _ := pDwm.Call(h, 9, uintptr(unsafe.Pointer(&r)), unsafe.Sizeof(r))
		if hr == 0 && r.w() > 0 && r.h() > 0 {
			return r, true
		}
	}
	return winRect(h)
}
func idle() uint32 {
	li := inputInfo{Size: 8}
	ok, _, _ := pLastInput.Call(uintptr(unsafe.Pointer(&li)))
	if ok == 0 {
		return 0
	}
	n, _, _ := pTicks.Call()
	return uint32(n) - li.Tick
}
func shellOpen(s string) error {
	r, _, _ := pShell.Call(0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(s))), 0, 0, swShow)
	if r <= 32 {
		return fmt.Errorf("Windows could not open it (%d)", r)
	}
	return nil
}
func messageBox(owner uintptr, title, text string, flags uintptr) uintptr {
	r, _, _ := pMsgBox.Call(owner, uintptr(unsafe.Pointer(wide(text))), uintptr(unsafe.Pointer(wide(title))), flags)
	return r
}
