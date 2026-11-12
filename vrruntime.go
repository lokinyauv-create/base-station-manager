package main

// Which VR runtime the power management follows.
//
// The stations used to be tied to SteamVR alone (the vrserver process). Monado
// has no vrserver - its service is both server and compositor - so under Monado
// the app never saw a session start or end. "auto" (the default) counts a
// session as running while either runtime is up; "steamvr" / "monado" follow
// only that one.
const (
	VRRuntimeAuto    = "auto"
	VRRuntimeSteamVR = "steamvr"
	VRRuntimeMonado  = "monado"
)

// Windows-style names: on Linux isProcRunning strips ".exe" and matches /proc comm.
const (
	steamVRProcess = "vrserver.exe"
	monadoProcess  = "monado-service.exe"
)

// vrProcessNames lists the processes that mean "a VR session is up" for a mode.
func vrProcessNames(mode string) []string {
	switch mode {
	case VRRuntimeSteamVR:
		return []string{steamVRProcess}
	case VRRuntimeMonado:
		return []string{monadoProcess}
	}
	return []string{steamVRProcess, monadoProcess}
}

// isVRRunning reports whether the chosen VR runtime (config.VRRuntime) is running.
func isVRRunning() (bool, error) {
	mode := VRRuntimeAuto
	if config != nil && config.VRRuntime != "" {
		mode = config.VRRuntime
	}

	var firstErr error
	for _, name := range vrProcessNames(mode) {
		running, err := isProcRunning(name)
		if running {
			return true, nil
		}
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return false, firstErr
}
