package main

import "runtime/debug"

// version is set by the release script:
// go build -ldflags "-X main.version=v0.1.0"
var version = ""

// versionString is the version this binary is: the one the release
// script built in, the module version from go install, or "dev".
func versionString(info *debug.BuildInfo) string {
	if version != "" {
		return version
	}
	if info != nil && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
