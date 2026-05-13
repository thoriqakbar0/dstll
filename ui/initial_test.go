package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInitialModelSupportsTypeScriptFiles(t *testing.T) {
	model := InitialModel(Config{})

	require.Contains(t, model.supportedFileTypes, ".ts")
	require.Contains(t, model.supportedFileTypes, ".tsx")
	require.Contains(t, model.filepicker.AllowedTypes, ".ts")
	require.Contains(t, model.filepicker.AllowedTypes, ".tsx")
	require.True(t, strings.Contains(model.unsupportedFileMsg, ".ts\n"))
	require.True(t, strings.Contains(model.unsupportedFileMsg, ".tsx\n"))
}
