package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/pion/stun/v3"
)

func TestMalformedSTUNResponse(t *testing.T) {
	raw := []byte{
		0x01, 0x01, 0x00, 0x04,
		0x21, 0x12, 0xa4, 0x42,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0x00, 0x20, 0x00, 0x00,
	}
	message := stun.New()
	// A tight buffer exposes the zero-length attribute panic in GO-2026-6163.
	message.Raw = raw[:len(raw):len(raw)]
	if err := message.Decode(); err != nil {
		t.Fatal(err)
	}
	var address stun.XORMappedAddress
	if err := address.GetFrom(message); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("malformed STUN attribute: got %v, want unexpected EOF", err)
	}
}

func TestPersistedPrivateKey(t *testing.T) {
	stateDir := t.TempDir()
	configPath := filepath.Join(stateDir, "config.json")
	if err := os.WriteFile(configPath, []byte(`{"PrivateKey":"key-material"}`), 0600); err != nil {
		t.Fatal(err)
	}

	if got := persistedPrivateKey(stateDir); got != "key-material" {
		t.Fatalf("persistedPrivateKey() = %q, want key-material", got)
	}
}

func TestPersistedPrivateKeyMissingConfig(t *testing.T) {
	if got := persistedPrivateKey(t.TempDir()); got != "" {
		t.Fatalf("persistedPrivateKey() = %q, want empty", got)
	}
}

func TestParsePorts(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{name: "empty uses fallback", value: "  ", want: []string{"80", "443", "554"}},
		{name: "trims and dedupes", value: "80, 443 ,80", want: []string{"80", "443"}},
		{name: "drops invalid", value: "22,abc,0,65536,8080", want: []string{"22", "8080"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := parsePorts(test.value, "80,443,554")
			if !slices.Equal(got, test.want) {
				t.Fatalf("parsePorts(%q) = %v, want %v", test.value, got, test.want)
			}
		})
	}
}

func TestParsePortsLimit(t *testing.T) {
	value := ""
	for port := 1000; port < 1000+maxForwardPorts+5; port++ {
		value += strconv.Itoa(port) + ","
	}

	if got := parsePorts(value, "80"); len(got) != maxForwardPorts {
		t.Fatalf("parsePorts() returned %d ports, want %d", len(got), maxForwardPorts)
	}
}
