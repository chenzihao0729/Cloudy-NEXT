package automix

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"netease-music-mygo/internal/speech"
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

// TestModelDownloadsRunInParallel keeps independent model assets from needlessly waiting on one another.
func TestModelDownloadsRunInParallel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	files := []speech.GzipFile{
		{Name: "a", GzSize: 4}, {Name: "b", GzSize: 4}, {Name: "c", GzSize: 4},
		{Name: "d", GzSize: 4}, {Name: "e", GzSize: 4},
	}
	var active, peak atomic.Int32
	var arrived atomic.Int32
	ready := make(chan struct{})
	var released atomic.Bool
	fetch := func(ctx context.Context, _ speech.GzipFile, got func(int64)) error {
		n := active.Add(1)
		defer active.Add(-1)
		for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
		}
		if arrived.Add(1) == 3 && released.CompareAndSwap(false, true) {
			close(ready)
		}
		select {
		case <-ready:
		case <-ctx.Done():
			return ctx.Err()
		}
		for i := int64(1); i <= 4; i++ {
			got(i)
		}
		return nil
	}
	var last atomic.Int64
	var regressed atomic.Bool
	err := downloadFiles(ctx, files, 10, 30, 3, fetch, func(done, _ int64) {
		if done < last.Load() {
			regressed.Store(true)
		}
		last.Store(done)
	})
	if err != nil {
		t.Fatal(err)
	}
	if peak.Load() != 3 {
		t.Fatalf("peak concurrent downloads = %d, want 3", peak.Load())
	}
	if last.Load() != 30 || regressed.Load() {
		t.Fatalf("final progress = %d, regressed = %v; want 30 without regression", last.Load(), regressed.Load())
	}
}
