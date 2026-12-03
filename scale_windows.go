package main

var (
	pWindowDPI   = win(user32, "GetDpiForWindow")
	pSaveDC      = win(gdi32, "SaveDC")
	pRestoreDC   = win(gdi32, "RestoreDC")
	pMapMode     = win(gdi32, "SetMapMode")
	pWindowExt   = win(gdi32, "SetWindowExtEx")
	pViewportExt = win(gdi32, "SetViewportExtEx")
)

// The probe is owned by this per-monitor-aware process, unlike a foreground
// app which might report system DPI or 96 even on a scaled monitor.
func (a *application) scaleFor(m monitorInfo) uiScale {
	if a.dpiProbe == 0 || pWindowDPI.Find() != nil {
		return baseDPI
	}
	if a.probeBounds != m.Bounds {
		x, y := m.Bounds.L+m.Bounds.w()/2, m.Bounds.T+m.Bounds.h()/2
		ok, _, _ := pPosition.Call(a.dpiProbe, 0, coord(x), coord(y), 1, 1, noActivate|noZ)
		if ok == 0 {
			return baseDPI
		}
		a.probeBounds = m.Bounds
	}
	v, _, _ := pWindowDPI.Call(a.dpiProbe)
	return uiScale(v)
}

// Lay out drawing in 96-DPI units without resampling text. Restore the DC
// before copying the physical pixels from the backing buffer.
func logicalDC(dc uintptr, s uiScale) (uiScale, func()) {
	if s.dpi() == baseDPI {
		return baseDPI, func() {}
	}
	saved, _, _ := pSaveDC.Call(dc)
	if saved == 0 {
		return baseDPI, func() {}
	}
	restore := func() { pRestoreDC.Call(dc, saved) }
	a, _, _ := pMapMode.Call(dc, 8) // MM_ANISOTROPIC
	b, _, _ := pWindowExt.Call(dc, baseDPI, baseDPI, 0)
	c, _, _ := pViewportExt.Call(dc, coord(s.dpi()), coord(s.dpi()), 0)
	if a == 0 || b == 0 || c == 0 {
		restore()
		return baseDPI, func() {}
	}
	return s, restore
}
