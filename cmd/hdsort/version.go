package main

// version is the Semantic Version string. Release builds replace it with
// -ldflags "-X main.version=vX.Y.Z". An unset or empty value stays v0.0.0.
var version = "v0.0.0"

// built is the commit time as RFC3339. Release builds replace it with
// -ldflags "-X main.built=<timestamp>". An unset value stays empty.
var built = ""

// Version returns the build version, or v0.0.0 when the linker left it empty.
func Version() string {
	if version == "" {
		return "v0.0.0"
	}
	return version
}

// Built returns the linked build time. Empty means the About panel omits the date.
func Built() string {
	return built
}
