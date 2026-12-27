package toolshared

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// resetForLLMLimit disables the cap so global state never leaks into other tests.
func resetForLLMLimit(t *testing.T) {
	t.Helper()
	t.Cleanup(func() { SetForLLMBytesLimit(0) })
}

// TestForLLMLimit_BelowLimitByteIdentical covers SDD case 1: content below the
// cap is returned byte-identical with no truncation marker.
func TestForLLMLimit_BelowLimitByteIdentical(t *testing.T) {
	resetForLLMLimit(t)
	SetForLLMBytesLimit(1024)

	content := "short tool output"
	tr := &ToolResult{ForLLM: content}
	got := tr.ContentForLLM()

	if got != content {
		t.Fatalf("below-limit output changed: got %q want %q", got, content)
	}
	if strings.Contains(got, "tool output truncated") {
		t.Fatalf("below-limit output unexpectedly contains truncation marker: %q", got)
	}
}

// TestForLLMLimit_AboveLimitPrefixAndMarker covers SDD case 2: above the cap the
// output preserves the prefix, carries the marker with both byte counts, and its
// total length stays within maxBytes + 256.
func TestForLLMLimit_AboveLimitPrefixAndMarker(t *testing.T) {
	resetForLLMLimit(t)
	const maxBytes = 100
	SetForLLMBytesLimit(maxBytes)

	content := strings.Repeat("a", 1000)
	tr := &ToolResult{ForLLM: content}
	got := tr.ContentForLLM()

	if !strings.HasPrefix(got, content[:maxBytes]) {
		t.Fatalf("output does not preserve the first %d bytes as prefix", maxBytes)
	}
	if !strings.Contains(got, "tool output truncated") {
		t.Fatalf("output missing truncation marker: %q", got)
	}
	if !strings.Contains(got, "showing first 100 of 1000 bytes") {
		t.Fatalf("marker missing byte counts: %q", got)
	}
	if len(got) > maxBytes+256 {
		t.Fatalf("output length %d exceeds maxBytes+256 (%d)", len(got), maxBytes+256)
	}
}

// TestForLLMLimit_DisabledUnchanged covers SDD case 3: maxBytes == 0 (disabled)
// leaves large content unchanged with no marker.
func TestForLLMLimit_DisabledUnchanged(t *testing.T) {
	resetForLLMLimit(t)
	SetForLLMBytesLimit(0)

	content := strings.Repeat("x", 200*1024) // 200 KiB, well above the 64 KiB default
	tr := &ToolResult{ForLLM: content}
	got := tr.ContentForLLM()

	if got != content {
		t.Fatalf("disabled cap changed content: len(got)=%d want %d", len(got), len(content))
	}
	if strings.Contains(got, "tool output truncated") {
		t.Fatalf("disabled cap produced a truncation marker")
	}
}

// TestForLLMLimit_MultibyteNoSplitRune covers SDD case 4: multibyte content is
// truncated to a valid UTF-8 string without splitting a rune at the cut.
func TestForLLMLimit_MultibyteNoSplitRune(t *testing.T) {
	resetForLLMLimit(t)
	const maxBytes = 50
	SetForLLMBytesLimit(maxBytes)

	// "é" is 2 bytes; emoji "🚀" is 4 bytes. Repeating guarantees the cut lands
	// mid-rune for most maxBytes values.
	content := strings.Repeat("é🚀", 100)
	tr := &ToolResult{ForLLM: content}
	got := tr.ContentForLLM()

	if !utf8.ValidString(got) {
		t.Fatalf("truncated output is not valid UTF-8")
	}
	// The prefix (before the marker) must end on a rune boundary: the byte right
	// after the prefix must be the start of the marker's leading newline, and the
	// prefix itself must be valid UTF-8.
	markerIdx := strings.Index(got, "\n\n[tool output truncated")
	if markerIdx < 0 {
		t.Fatalf("marker not found in truncated output")
	}
	prefix := got[:markerIdx]
	if !utf8.ValidString(prefix) {
		t.Fatalf("truncated prefix is not valid UTF-8 (split rune)")
	}
	if len(prefix) > maxBytes {
		t.Fatalf("prefix length %d exceeds maxBytes %d", len(prefix), maxBytes)
	}
}

// TestForLLMLimit_SetterGetterRoundtrip covers SDD case 5: setter/getter
// roundtrip and negative values disabling the cap.
func TestForLLMLimit_SetterGetterRoundtrip(t *testing.T) {
	resetForLLMLimit(t)

	SetForLLMBytesLimit(12345)
	if got := ForLLMBytesLimit(); got != 12345 {
		t.Fatalf("roundtrip mismatch: got %d want 12345", got)
	}

	SetForLLMBytesLimit(-1)
	if got := ForLLMBytesLimit(); got != 0 {
		t.Fatalf("negative limit should disable (0): got %d", got)
	}

	SetForLLMBytesLimit(0)
	if got := ForLLMBytesLimit(); got != 0 {
		t.Fatalf("zero limit should disable (0): got %d", got)
	}
}

// TestForLLMLimit_AppliesToAssembledString covers SDD case 6: the cap applies to
// the assembled string including the artifact note, not just ForLLM.
func TestForLLMLimit_AppliesToAssembledString(t *testing.T) {
	resetForLLMLimit(t)
	const maxBytes = 100
	SetForLLMBytesLimit(maxBytes)

	tr := &ToolResult{
		ForLLM:       strings.Repeat("b", 1000),
		ArtifactTags: []string{"/tmp/artifact.png"},
	}
	got := tr.ContentForLLM()

	if len(got) > maxBytes+256 {
		t.Fatalf("assembled output length %d exceeds maxBytes+256 (%d)", len(got), maxBytes+256)
	}
	if !strings.Contains(got, "tool output truncated") {
		t.Fatalf("assembled output missing truncation marker: %q", got)
	}
}

// TestForLLMLimit_ExactBoundaryUnchanged covers SDD case 7: content exactly at
// the cap is returned unchanged with no marker.
func TestForLLMLimit_ExactBoundaryUnchanged(t *testing.T) {
	resetForLLMLimit(t)
	const maxBytes = 64
	SetForLLMBytesLimit(maxBytes)

	content := strings.Repeat("c", maxBytes)
	tr := &ToolResult{ForLLM: content}
	got := tr.ContentForLLM()

	if got != content {
		t.Fatalf("exact-boundary content changed: len(got)=%d want %d", len(got), len(content))
	}
	if strings.Contains(got, "tool output truncated") {
		t.Fatalf("exact-boundary content produced a truncation marker")
	}
}
