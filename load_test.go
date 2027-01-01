package maxibot

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoadPolling(t *testing.T) {
	if os.Getenv("MAXIBOT_LOAD") != "1" {
		t.Skip("set MAXIBOT_LOAD=1")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	page := 0
	b := pollingBot(t, func(r *http.Request) (*http.Response, error) {
		page++
		if page > 100 {
			return nil, fmt.Errorf("extra poll")
		}
		var buf strings.Builder
		buf.WriteString(`{"updates":[`)
		for i := 0; i < 1000; i++ {
			if i > 0 {
				buf.WriteByte(',')
			}
			id := (page-1)*1000 + i
			fmt.Fprintf(&buf, `{"update_type":"message_created","timestamp":%d,"message":{"sender":{"user_id":%d},"body":{"mid":"mid.%d","text":"/load"}}}`, id/100+1, id%100+1, id)
		}
		fmt.Fprintf(&buf, `],"marker":%d}`, page)
		return pollResponse(200, buf.String())
	})
	if err := b.Pre(Deduplicate(time.Minute, 4096)); err != nil {
		t.Fatal(err)
	}
	var counts [100]atomic.Int64
	if err := b.Handle("/load", func(c Context) error {
		if counts[c.Sender().UserID-1].Add(1) != c.Update().Timestamp {
			return fmt.Errorf("out of order")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	snapshot := func() (uint64, int) {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc, runtime.NumGoroutine()
	}
	before, g := snapshot()
	start := time.Now()
	err := b.StartConcurrent(ctx, WorkerOptions{Workers: 8, PollOptions: PollOptions{GetUpdatesOptions: GetUpdatesOptions{Limit: 1000}, SaveMarker: func(_ context.Context, m int64) error {
		if m != int64(page) {
			return fmt.Errorf("marker %d", m)
		}
		if m == 100 {
			cancel()
		}
		return nil
	}}})
	elapsed := time.Since(start)
	if err != nil && err != context.Canceled {
		t.Fatal(err)
	}
	for i := range counts {
		if counts[i].Load() != 1000 {
			t.Fatal(i, counts[i].Load())
		}
	}
	after, h := snapshot()
	runtime.KeepAlive(b)
	t.Logf("%.0f events/s, heap after GC %+d bytes, goroutines %d -> %d", 100000/elapsed.Seconds(), int64(after)-int64(before), g, h)
}
