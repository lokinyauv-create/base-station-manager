# mod: monado — power the stations with Monado as well as SteamVR

**Branch:** `mod/monado` · **Depends on:** steamvr-lifecycle · **Platforms:** Linux (Windows: `monado-service.exe`)

[All mods](../README.md)

## Problem

The power management (wake on session start, sleep + quit on session end) watched only the
`vrserver` process. Monado has no `vrserver`, so under Monado the stations were never woken
or put to sleep by the app, and it never quit with the session.

## What it does

* `isVRRunning()` (`vrruntime.go`) replaces every `vrserver` check. It counts a session as
  running while `vrserver` **or** `monado-service` is up.
* New setting `vr_runtime` (Settings → "VR runtime"): `auto` (default), `steamvr` or `monado`.
  `steamvr` / `monado` follow only that runtime.
* The 20 s restart grace (`steamVRStopGrace`) and the "runtime is back, cancel exit" check in
  `Shutdown()` apply to both runtimes.

*AI disclosure: written with Claude (Anthropic).*
