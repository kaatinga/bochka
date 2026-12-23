package bochka_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/kaatinga/bochka"
)

// logRecorder is a testing.TB that keeps everything passed to Logf.
type logRecorder struct {
	testing.TB
	logs strings.Builder
}

func (r *logRecorder) Logf(format string, args ...any) {
	fmt.Fprintf(&r.logs, format+"\n", args...)
}

func Test_PrintLogsAfterContextExpired(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	recorder := &logRecorder{TB: t}
	helper := bochka.NewRedis(recorder, ctx)
	if err := helper.Start(); err != nil {
		t.Fatalf("failed to start Redis container: %v", err)
	}

	cancel()
	helper.PrintLogs()

	if got := recorder.logs.String(); !strings.Contains(got, "Ready to accept connections") {
		t.Errorf("PrintLogs() did not print the container logs, got: %s", got)
	}
}

func Test_PrintLogsWithoutContainer(t *testing.T) {
	recorder := &logRecorder{TB: t}
	helper := bochka.NewRedis(recorder, t.Context())
	helper.PrintLogs()

	if got := recorder.logs.String(); !strings.Contains(got, "was not created") {
		t.Errorf("PrintLogs() = %q, want a note about the missing container", got)
	}
}

func Benchmark_RedisPing(b *testing.B) {
	helper := bochka.NewRedis(b, b.Context())
	if err := helper.Start(); err != nil {
		b.Fatalf("failed to start Redis container: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{Addr: helper.Service().Addr()})
	defer func() { _ = rdb.Close() }()

	for b.Loop() {
		if err := rdb.Ping(b.Context()).Err(); err != nil {
			b.Fatalf("redis ping: %v", err)
		}
	}
}
