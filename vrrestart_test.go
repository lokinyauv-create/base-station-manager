package main

import (
	"testing"
	"time"
)

func TestIsVRRestartCommand(t *testing.T) {
	for _, c := range []struct {
		argv []string
		want bool
	}{
		{[]string{"/usr/bin/env", "/home/x/.local/bin/vr-start"}, true},
		{[]string{"bash", "/home/x/.local/bin/vr-start", "start"}, true},
		{[]string{"bash", "/home/x/.local/bin/vr-start", "restart"}, true},
		{[]string{"bash", "/home/x/.local/bin/vr-start", "stop"}, false},
		{[]string{"bash", "/home/x/.local/bin/vr-start", "wayvr"}, false},
		{[]string{"bash", "/home/x/.local/bin/vr-hmd-reboot"}, true},
		{[]string{"bash", "-c", "cat vr-start"}, false},
		{[]string{""}, false},
	} {
		if got := isVRRestartCommand(c.argv); got != c.want {
			t.Errorf("%q: got %v, want %v", c.argv, got, c.want)
		}
	}
}

func TestStopGrace(t *testing.T) {
	t0 := time.Now()
	at := func(s int) time.Time { return t0.Add(time.Duration(s) * time.Second) }
	var g stopGrace
	// a real end: 20 s
	if !g.stillUp(at(0), false) || !g.stillUp(at(19), false) || g.stillUp(at(20), false) {
		t.Error("a plain stop must end after the grace period")
	}
	// 2026-12-31: the headset was rebooted, VR was away for 36 s
	g.reset()
	for s := 0; s <= 36; s++ {
		if !g.stillUp(at(s), s >= 4) {
			t.Fatalf("stations would sleep in the middle of a restart, at %d s", s)
		}
	}
	if !g.stillUp(at(55), false) || g.stillUp(at(57), false) {
		t.Error("the grace period must run from the end of the restart")
	}
	// a hung script does not hold them for ever
	g.reset()
	up := true
	for s := 0; s <= 300; s++ {
		up = g.stillUp(at(s), true)
	}
	if up {
		t.Error("a hung restart must not keep the stations on")
	}
}
