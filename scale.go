package main

const baseDPI = 96

type uiScale int32

func (s uiScale) dpi() int32 {
	if s < 48 || s > 768 {
		return baseDPI
	}
	return int32(s)
}

func (s uiScale) px(logical int32) int32 {
	if logical < 0 {
		return -s.px(-logical)
	}
	return (logical*s.dpi() + baseDPI/2) / baseDPI
}

func (s uiScale) units(physical int32) int32 {
	if physical < 0 {
		return -s.units(-physical)
	}
	return (physical*baseDPI + s.dpi()/2) / s.dpi()
}

func beanPosition(right, bottom int32, scale uiScale) replyLayout {
	return replyLayout{
		right - scale.px(62), bottom - scale.px(40),
		scale.px(44), scale.px(30),
	}
}
