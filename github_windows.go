package main

import (
	"context"
	"fmt"
	"time"
)

type liveGitHub struct {
	client      githubClient
	proof       githubPermit
	reason      string
	due, expiry time.Time
}
type gitHubReply struct {
	checked bool
	client  githubClient
	proof   githubPermit
	outcome githubResult
	err     error
}

func (a *application) cancelGitHub() {
	a.githubArmed = nil
	if a.githubCancel != nil {
		a.githubCancel()
		a.githubCancel = nil
	}
}
func (a *application) checkGitHubBait() {
	if a.m.Paused || a.m.Rehearsal || a.githubBusy || a.githubArmed != nil {
		return
	}
	cfg, ok := gitConfig()
	if !ok {
		a.alert("Real PR pranks are off. See DEVELOPMENT.md for the two local opt-in inputs.")
		return
	}
	a.githubBusy = true
	ctx, cancel := context.WithTimeout(context.Background(), 17*time.Second)
	a.githubCancel = cancel
	go func() {
		defer cancel()
		c := newGitHub(cfg)
		proof, err := c.preview(ctx)
		a.githubResults <- gitHubReply{checked: true, client: c, proof: proof, err: err}
	}()
}
func (a *application) handleGitHubReply() bool {
	select {
	case reply := <-a.githubResults:
		allowed := a.githubCancel != nil
		a.githubCancel = nil
		a.githubBusy = false
		if !reply.checked {
			a.audit("GitHub PR", reply.outcome.Message, "Inspect the exact PR in GitHub; reopen it yourself if wanted.")
			if !a.m.Paused && a.scene == nil {
				a.play(Event{Kind: "speak", Text: reply.outcome.Message}, false, nil)
			}
			return true
		}
		if a.m.Paused || a.m.Rehearsal || !allowed {
			return true
		}
		if reply.err != nil {
			a.audit("GitHub PR preview", reply.err.Error(), "No GitHub changes were made.")
			a.alert(reply.err.Error() + "\r\n\r\nNo GitHub changes were made.")
			return true
		}
		reason := githubReasons[a.rand.Intn(len(githubReasons))]
		prompt := fmt.Sprintf("Arm the occupant to close exactly this draft PR once?\r\n\r\n%s\r\n%s\r\n\r\nAfter closing it, it will try to post this comment:\r\n\r\n%s\r\n\r\nThis may send GitHub notifications. No branch is deleted. This single-use permission expires in 10 minutes.", reply.client.config.Target, reply.proof.Title, reason)
		a.busy = true
		ok := messageBox(a.host, appName, prompt, 0x00000124)
		a.busy = false
		if ok == 6 && !a.m.Paused && !a.m.Rehearsal {
			now := time.Now()
			a.githubArmed = &liveGitHub{reply.client, reply.proof, reason, now.Add(between(a.rand, 40*time.Second, 3*time.Minute)), now.Add(10 * time.Minute)}
			a.audit("GitHub PR armed", "One exact draft can be closed before its permission expires.", "Disarm GitHub prank, enable rehearsal, pause or quit.")
		}
		return true
	default:
		return false
	}
}
func (a *application) runGitHubBait() {
	p := a.githubArmed
	a.githubArmed = nil
	if p == nil || a.githubBusy || a.m.Paused || a.m.Rehearsal || time.Now().After(p.expiry) {
		return
	}
	a.githubBusy = true
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	a.githubCancel = cancel
	go func() {
		defer cancel()
		result := p.client.closeBait(ctx, p.proof, p.reason, false)
		a.githubResults <- gitHubReply{outcome: result}
	}()
}
