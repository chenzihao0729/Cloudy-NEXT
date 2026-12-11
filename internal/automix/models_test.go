package automix

import (
	"strings"
	"testing"
)

// TestModelAssetsUseCloudyNextRelease keeps model downloads on the owner's release mirror.
func TestModelAssetsUseCloudyNextRelease(t *testing.T) {
	const want = "https://github.com/chenzihao0729/Cloudy-NEXT/releases/download/automix-models-1/"
	for _, file := range modelFiles {
		if !strings.HasPrefix(file.URL, want) {
			t.Errorf("%s URL = %q, want prefix %q", file.Name, file.URL, want)
		}
	}
}
