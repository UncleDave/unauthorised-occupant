package main

import "time"

func (a *application) pokeBean() {
	if a.scene != nil || a.inMenu || a.busy || a.blockedHere(a.desktopForeground()) {
		return
	}
	e, ok := a.m.beanPoke(time.Now(), a.rand)
	if !ok {
		return
	}
	a.persist()
	a.play(e, false, nil)
}
