//go:build cgo && (linux || darwin || freebsd)

package manager

// nativeSupported mirrors the build constraint of the standard library's
// plugin package: in any other build plugin.Open always fails.
const nativeSupported = true
