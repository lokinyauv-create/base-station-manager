package main

import (
	"reflect"
	"testing"
)

func TestVRProcessNames(t *testing.T) {
	cases := map[string][]string{
		VRRuntimeAuto:    {steamVRProcess, monadoProcess},
		"":               {steamVRProcess, monadoProcess},
		"nonsense":       {steamVRProcess, monadoProcess},
		VRRuntimeSteamVR: {steamVRProcess},
		VRRuntimeMonado:  {monadoProcess},
	}
	for mode, want := range cases {
		if got := vrProcessNames(mode); !reflect.DeepEqual(got, want) {
			t.Errorf("mode %q: got %v, want %v", mode, got, want)
		}
	}
}

func TestIsVRRunningWithoutRuntime(t *testing.T) {
	old := config
	defer func() { config = old }()
	// A runtime nobody runs must read as "not running", never as an error.
	config = &Configuration{VRRuntime: VRRuntimeMonado}
	if running, err := isVRRunning(); err != nil {
		t.Fatal(err)
	} else if running {
		t.Skip("monado-service is running on this machine")
	}
}
