package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRunWithStreamsUsesInjectedOutput(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer
	streams := NewIOStreamsWithTTY(strings.NewReader(""), &out, &errOut, false, false)

	oldStdout := os.Stdout
	code := RunWithStreams([]string{"--help"}, streams)

	if os.Stdout != oldStdout {
		t.Fatal("RunWithStreams must not replace os.Stdout")
	}
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d; stderr: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Usage: threatcl") {
		t.Fatalf("expected help output in injected stdout, got %q", out.String())
	}
}
