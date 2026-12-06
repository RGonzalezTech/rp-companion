//go:build server

package main

// isServerMode is true when the binary is compiled with -tags server
// (headless HTTP mode for E2E tests and Linux/Darwin cross-compiles).
const isServerMode = true
