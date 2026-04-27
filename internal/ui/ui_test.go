package ui

import (
	"bytes"
	"strings"
	"testing"
)

func TestStatusBadge(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	badge := w.StatusBadge(StatusPass, "validated")
	if badge != "✓ VALIDATED" {
		t.Errorf("Expected '✓ VALIDATED', got '%s'", badge)
	}

	badge = w.StatusBadge(StatusFail, "failed")
	if badge != "✗ FAILED" {
		t.Errorf("Expected '✗ FAILED', got '%s'", badge)
	}

	badge = w.StatusBadge(StatusWarn, "warning")
	if badge != "⚠ WARNING" {
		t.Errorf("Expected '⚠ WARNING', got '%s'", badge)
	}
}

func TestPostureIndicator(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	w.PostureIndicator(StatusPass, "validated", "3 threatmodels", "2 files", "0 warnings")
	out := buf.String()

	if !strings.Contains(out, "VALIDATED") {
		t.Errorf("Expected output to contain 'VALIDATED', got '%s'", out)
	}
	if !strings.Contains(out, "3 threatmodels") {
		t.Errorf("Expected output to contain '3 threatmodels', got '%s'", out)
	}
	if !strings.Contains(out, "·") {
		t.Errorf("Expected output to contain separator '·', got '%s'", out)
	}
}

func TestSuccess(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	w.Success("File created")
	out := buf.String()

	if !strings.Contains(out, "✓") {
		t.Errorf("Expected output to contain '✓', got '%s'", out)
	}
	if !strings.Contains(out, "File created") {
		t.Errorf("Expected output to contain 'File created', got '%s'", out)
	}
}

func TestError(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	w.Error("Something broke")
	out := buf.String()

	if !strings.Contains(out, "✗") {
		t.Errorf("Expected output to contain '✗', got '%s'", out)
	}
	if !strings.Contains(out, "Something broke") {
		t.Errorf("Expected output to contain 'Something broke', got '%s'", out)
	}
}

func TestWarning(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	w.Warning("Be careful")
	out := buf.String()

	if !strings.Contains(out, "⚠") {
		t.Errorf("Expected output to contain '⚠', got '%s'", out)
	}
	if !strings.Contains(out, "Be careful") {
		t.Errorf("Expected output to contain 'Be careful', got '%s'", out)
	}
}

func TestInfo(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	w.Info("Loading files")
	out := buf.String()

	if !strings.Contains(out, "›") {
		t.Errorf("Expected output to contain '›', got '%s'", out)
	}
	if !strings.Contains(out, "Loading files") {
		t.Errorf("Expected output to contain 'Loading files', got '%s'", out)
	}
}

func TestHeader(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	w.Header("Test Section")
	out := buf.String()

	if !strings.Contains(out, "Test Section") {
		t.Errorf("Expected output to contain 'Test Section', got '%s'", out)
	}
	if !strings.Contains(out, "─") {
		t.Errorf("Expected output to contain rule '─', got '%s'", out)
	}
}

func TestKeyValue(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	w.KeyValue("Email", "user@example.com", 12)
	out := buf.String()

	if !strings.Contains(out, "Email:") {
		t.Errorf("Expected output to contain 'Email:', got '%s'", out)
	}
	if !strings.Contains(out, "user@example.com") {
		t.Errorf("Expected output to contain 'user@example.com', got '%s'", out)
	}
}

func TestTable(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	headers := []string{"#", "Name", "Author"}
	rows := [][]string{
		{"1", "Threat Model A", "Alice"},
		{"2", "Threat Model B", "Bob"},
	}

	w.Table(headers, rows)
	out := buf.String()

	if !strings.Contains(out, "#") {
		t.Errorf("Expected output to contain '#', got '%s'", out)
	}
	if !strings.Contains(out, "Name") {
		t.Errorf("Expected output to contain 'Name', got '%s'", out)
	}
	if !strings.Contains(out, "Threat Model A") {
		t.Errorf("Expected output to contain 'Threat Model A', got '%s'", out)
	}
	if !strings.Contains(out, "─") {
		t.Errorf("Expected output to contain separator '─', got '%s'", out)
	}
}

func TestTableEmpty(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	w.Table([]string{}, nil)
	if buf.Len() != 0 {
		t.Errorf("Expected empty output for empty table, got '%s'", buf.String())
	}
}

func TestDimBoldPrimary_NonTTY(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	// In non-TTY mode, these should return plain text
	if w.Dim("test") != "test" {
		t.Errorf("Dim should return plain text in non-TTY mode")
	}
	if w.Bold("test") != "test" {
		t.Errorf("Bold should return plain text in non-TTY mode")
	}
	if w.Primary("test") != "test" {
		t.Errorf("Primary should return plain text in non-TTY mode")
	}
}

func TestSpinner_NonTTY(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NewWithTTY(buf, false)

	stop := w.Spinner("Loading")
	stop()

	out := buf.String()
	if !strings.Contains(out, "Loading") {
		t.Errorf("Expected output to contain 'Loading', got '%s'", out)
	}
}
