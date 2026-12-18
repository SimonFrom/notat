package main

import (
	"runtime/debug"
	"testing"
)

func TestVersionString(t *testing.T) {
	if got := versionString(nil); got != "dev" {
		t.Errorf("no info = %q", got)
	}
	devel := &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}
	if got := versionString(devel); got != "dev" {
		t.Errorf("local build = %q", got)
	}
	installed := &debug.BuildInfo{Main: debug.Module{Version: "v0.1.0"}}
	if got := versionString(installed); got != "v0.1.0" {
		t.Errorf("go install = %q", got)
	}
	version = "v0.2.0"
	defer func() { version = "" }()
	if got := versionString(installed); got != "v0.2.0" {
		t.Errorf("release build = %q", got)
	}
}
