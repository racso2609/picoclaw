package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestGetForLLMLimitBytes_ZeroValueUsesDefault covers SDD case 8: a zero-value
// ToolsConfig resolves to DefaultForLLMLimitBytes.
func TestGetForLLMLimitBytes_ZeroValueUsesDefault(t *testing.T) {
	var tc ToolsConfig
	assert.Equal(t, DefaultForLLMLimitBytes, tc.GetForLLMLimitBytes())
}

// TestGetForLLMLimitBytes_NegativeDisables covers SDD case 9 (negative): a
// negative value disables the cap (returns 0).
func TestGetForLLMLimitBytes_NegativeDisables(t *testing.T) {
	tc := ToolsConfig{ForLLMLimitBytes: -1}
	assert.Equal(t, 0, tc.GetForLLMLimitBytes())
}

// TestGetForLLMLimitBytes_PositivePassthrough covers SDD case 9 (positive): a
// positive value is passed through unchanged.
func TestGetForLLMLimitBytes_PositivePassthrough(t *testing.T) {
	tc := ToolsConfig{ForLLMLimitBytes: 4096}
	assert.Equal(t, 4096, tc.GetForLLMLimitBytes())
}

// TestGetForLLMLimitBytes_NilReceiverUsesDefault covers SDD case 9 (nil): a nil
// receiver resolves to DefaultForLLMLimitBytes.
func TestGetForLLMLimitBytes_NilReceiverUsesDefault(t *testing.T) {
	var tc *ToolsConfig
	assert.Equal(t, DefaultForLLMLimitBytes, tc.GetForLLMLimitBytes())
}

// TestGetForLLMLimitBytes_DefaultConfigExposesDefault covers SDD case 10: the
// default config from defaults.go exposes ForLLMLimitBytes == DefaultForLLMLimitBytes.
func TestGetForLLMLimitBytes_DefaultConfigExposesDefault(t *testing.T) {
	cfg := DefaultConfig()
	assert.Equal(t, DefaultForLLMLimitBytes, cfg.Tools.ForLLMLimitBytes)
	assert.Equal(t, DefaultForLLMLimitBytes, cfg.Tools.GetForLLMLimitBytes())
}
