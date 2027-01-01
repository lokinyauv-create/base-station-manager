package main

import (
	"path/filepath"
	"time"
)

// vrRestartMaxHold is the longest a running restart may keep the stations on: a hung
// script must not leave them on for ever.
const vrRestartMaxHold = 4 * time.Minute

// isVRRestartCommand reports whether a command line is a script that is about to bring VR (back) up:
// `vr-start [start|restart]`, or `vr-hmd-reboot`, which reboots the headset between two sessions and
// takes longer than steamVRStopGrace. `vr-start stop` really ends the session.
func isVRRestartCommand(argv []string) bool {
	for i := 0; i < len(argv) && i < 2; i++ { // the script itself, or its interpreter first
		switch filepath.Base(argv[i]) {
		case "vr-hmd-reboot":
			return true
		case "vr-start":
			if i+1 >= len(argv) || argv[i+1] == "" {
				return true
			}
			return argv[i+1] == "start" || argv[i+1] == "restart"
		}
	}
	return false
}

// stopGrace decides whether a session without a VR process still counts as running.
type stopGrace struct {
	missingSince time.Time // first moment without VR
	graceFrom    time.Time // start of the grace period: moves along while VR is being restarted
}

func (g *stopGrace) reset() { *g = stopGrace{} }

func (g *stopGrace) stillUp(now time.Time, restarting bool) bool {
	if g.missingSince.IsZero() {
		g.missingSince, g.graceFrom = now, now
	}
	if restarting && now.Sub(g.missingSince) < vrRestartMaxHold {
		g.graceFrom = now
	}
	return now.Sub(g.graceFrom) < steamVRStopGrace
}
