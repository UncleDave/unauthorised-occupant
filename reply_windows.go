package main

import (
	"syscall"
	"time"
	"unsafe"
)

func (a *application) openReply(s *scene) {
	id := a.m.Question
	q, ok := questions[id]
	if !ok {
		return
	}
	a.replyID = id // One attempt per visit; tray fallback if Windows refuses it.
	d := s.scale.px
	w := s.scale.units(min(d(416), s.work.w()))
	controls := layoutReplyControls(w, len(q.choices))
	r := placeReplyAtHeight(s.work.L, s.work.T, s.work.R, s.work.B, s.target.X, s.target.Y, s.scale, controls.height)
	if r.width < d(260) || r.height < d(controls.height) {
		a.currentText = q.text + " [Answer in the tray.]"
		return
	}
	h, _, _ := pCreate.Call(exTool|exTop, uintptr(unsafe.Pointer(wide(names[replyClass]))), uintptr(unsafe.Pointer(wide("The Occupant: a question"))), wsPopup|0x00800000, coord(r.x), coord(r.y), coord(r.width), coord(r.height), a.host, 0, a.instance, 0)
	if h == 0 {
		a.currentText = q.text + " [Answer in the tray.]"
		return
	}
	a.reply, a.replyFooter = h, controls.footer
	a.replyFont, _, _ = pFont.Call(coord(d(-15)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	complete := true
	create := func(class, label string, id uintptr, x, y, w, height int32, extra uintptr) uintptr {
		const wsChildVisible = 0x50010000 // WS_CHILD | WS_VISIBLE | WS_TABSTOP
		c, _, _ := pCreate.Call(0, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(label))), wsChildVisible|extra, coord(d(x)), coord(d(y)), coord(d(w)), coord(d(height)), h, id, a.instance, 0)
		if c == 0 {
			complete = false
			return 0
		}
		font := a.replyFont
		if font == 0 {
			font, _, _ = pStock.Call(17)
		}
		pSend.Call(c, 0x0030, font, 1)
		return c
	}
	if len(q.choices) == 0 {
		a.replyEdit = create("EDIT", "", 405, 14, 86, w-111, 28, 0x00800080) // WS_BORDER | ES_AUTOHSCROLL
		if a.replyEdit != 0 {
			pSend.Call(a.replyEdit, 0x00c5, 120, 0) // EM_SETLIMITTEXT in UTF-16 code units.
		}
		create("BUTTON", "File reply", 404, w-89, 84, 73, 31, 0)
		a.replyHint = "Up to 60 characters. Saved on this PC."
	} else {
		for i, choice := range q.choices {
			b := controls.buttons[i]
			create("BUTTON", choice, uintptr(401+i), b.x, b.y, b.width, b.height, 0x2000) // BS_MULTILINE
		}
		a.replyHint = "You can also answer from the tray."
	}
	if !complete {
		a.closeReply()
		a.replyID = id
		a.currentText = q.text + " [Answer in the tray.]"
		return
	}
	// The panel never interrupts typing. A deliberate click lets native
	// controls take focus, while the independent sprite remains click-through.
	pShow.Call(h, swNoActivate)
}

func (a *application) closeReply() {
	h := a.reply
	a.reply, a.replyEdit, a.replyFooter = 0, 0, 0
	a.replyID, a.replyHint = "", ""
	if h != 0 {
		pDestroy.Call(h)
	}
	if a.replyFont != 0 {
		pDel.Call(a.replyFont)
		a.replyFont = 0
	}
}

func (a *application) replyCurrent() bool {
	return a.reply != 0 && a.replyID != "" && a.replyID == a.m.Question &&
		a.scene != nil && a.scene.event.Kind == "ask" && !a.m.Paused
}

func (a *application) replySaved() {
	a.closeReply()
	if s := a.scene; s != nil && s.event.Kind == "ask" {
		s.answeredAt = time.Now()
		a.currentText = "Filed."
		a.style = "file"
	}
	a.persist()
	pTray.Call(1, uintptr(unsafe.Pointer(a.notify())))
}

func (a *application) chooseReply(choice int) {
	if a.replyCurrent() && a.m.answer(choice, time.Now(), a.rand) {
		a.replySaved()
	}
}

func (a *application) submitReply() {
	if !a.replyCurrent() || a.replyEdit == 0 {
		return
	}
	n, _, _ := pTextLength.Call(a.replyEdit)
	if n > 0 && n <= 120 {
		var buf [121]uint16
		pGetText.Call(a.replyEdit, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if a.m.answerText(syscall.UTF16ToString(buf[:]), time.Now(), a.rand) {
			a.replySaved()
			return
		}
	}
	a.replyHint = "Use 1 to 60 characters on a single line."
	pInvalidate.Call(a.reply, 0, 0)
}

func (a *application) paintReply() {
	h := a.reply
	var ps paintStruct
	dc, _, _ := pBegin.Call(h, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 {
		return
	}
	defer pEnd.Call(h, uintptr(unsafe.Pointer(&ps)))
	var r rect
	pGetClient.Call(h, uintptr(unsafe.Pointer(&r)))
	fill(dc, r, rgb(255, 244, 215))
	scale := uiScale(baseDPI)
	if a.scene != nil {
		scale = a.scene.scale
	}
	used, restore := logicalDC(dc, scale)
	defer restore()
	r.R, r.B = used.units(r.R), used.units(r.B)
	pBk.Call(dc, 1)
	pColor.Call(dc, uintptr(rgb(113, 64, 43)))
	drawText(dc, "THE OCCUPANT  •  QUESTION", rect{14, 9, r.R - 14, 28}, -13, 700, 0x24)
	pColor.Call(dc, uintptr(rgb(38, 32, 34)))
	drawText(dc, questions[a.replyID].text, rect{14, 31, r.R - 14, 80}, -18, 600, 0x10|0x800)
	drawText(dc, a.replyHint, rect{14, a.replyFooter, r.R - 14, r.B}, -12, 400, 0x24)
}
