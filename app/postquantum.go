package main

import (
	"log"
	"os"
	"strings"
)

// Post-quantum (ML-KEM) modes. The embedded client has no option for them, so
// they are passed through the environment variables upstream reads.
const (
	postQuantumOff        = "off"
	postQuantumPermissive = "permissive"
	postQuantumStrict     = "strict"

	envMLKEMEnabled = "NB_ENABLE_PQ_MLKEM"
	envMLKEMStrict  = "NB_PQ_MLKEM_STRICT"
)

// parsePostQuantum normalises the PostQuantum parameter, falling back to off.
func parsePostQuantum(value string) string {
	mode := strings.ToLower(strings.TrimSpace(value))
	switch mode {
	case postQuantumOff, postQuantumPermissive, postQuantumStrict:
		return mode
	case "":
		return postQuantumOff
	}
	log.Printf("ignoring invalid post-quantum mode %q, using %s", value, postQuantumOff)
	return postQuantumOff
}

// applyPostQuantum sets the upstream ML-KEM environment variables for mode.
// A minimum mode set in the NetBird account still applies on top of off.
func applyPostQuantum(mode string) {
	enabled, strict := "off", "off"
	switch mode {
	case postQuantumPermissive:
		enabled = "on"
	case postQuantumStrict:
		enabled, strict = "on", "on"
	}
	_ = os.Setenv(envMLKEMEnabled, enabled)
	_ = os.Setenv(envMLKEMStrict, strict)
}

// postQuantumModeName names the mode the client runs, after the account minimum.
func postQuantumModeName(enabled, strict bool) string {
	switch {
	case enabled && strict:
		return postQuantumStrict
	case enabled:
		return postQuantumPermissive
	}
	return postQuantumOff
}
