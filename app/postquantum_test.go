package main

import "testing"

// Checks through upstream's own resolution that the environment variables we
// set still turn ML-KEM on, so a rename upstream fails here.
func TestApplyPostQuantum(t *testing.T) {
	client := newTestClient(t)
	config, err := client.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		value               string
		wantEnabled, strict bool
	}{
		{"", false, false},
		{"off", false, false},
		{" Permissive ", true, false},
		{"strict", true, true},
		{"bogus", false, false},
	} {
		t.Setenv(envMLKEMEnabled, "")
		t.Setenv(envMLKEMStrict, "")
		mode := parsePostQuantum(test.value)
		applyPostQuantum(mode)
		enabled, strict := config.MLKEMInEffect()
		if enabled != test.wantEnabled || strict != test.strict {
			t.Errorf("%q: ML-KEM enabled=%t strict=%t, want %t %t", test.value, enabled, strict, test.wantEnabled, test.strict)
		}
		if got := postQuantumModeName(enabled, strict); got != mode {
			t.Errorf("%q: mode name %q, want %q", test.value, got, mode)
		}
	}
}
