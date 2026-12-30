package sysproxy

import (
	"context"
	"log/slog"
	"sync/atomic"
)

var globalLog atomic.Pointer[slog.Logger]

// SetLogger installs l as the logger for all sysproxy operations. Pass nil to
// disable logging (the default). Safe for concurrent use.
//
// Every Set, Unset, SetMulti, SetPAC, WriteAppConfig and ClearAppConfig call
// emits one record: at Info when it succeeded, at Warn when it ended with a
// non-critical error (see IsNonCritical) and at Error otherwise. Steps that
// failed but were skipped on purpose are logged at Warn. Passwords in proxy
// URLs are masked (user:***@host).
//
//	sysproxy.SetLogger(slog.Default())
//	sysproxy.SetLogger(slog.New(slog.NewJSONHandler(os.Stderr, nil)).With("component", "proxy"))
func SetLogger(l *slog.Logger) {
	globalLog.Store(l)
}

// logResult records the outcome of a public operation; err may be nil.
func logResult(ctx context.Context, msg string, err error, args ...any) {
	l := globalLog.Load()
	if l == nil {
		return
	}
	level := slog.LevelInfo
	if err != nil {
		level = slog.LevelError
		if IsNonCritical(err) {
			level = slog.LevelWarn
		}
		args = append(args, slog.Any("err", err))
	}
	l.Log(normalizeContext(ctx), level, msg, args...)
}

// logWarn records a failure that was deliberately ignored or worked around.
func logWarn(ctx context.Context, msg string, args ...any) {
	if l := globalLog.Load(); l != nil {
		l.Log(normalizeContext(ctx), slog.LevelWarn, msg, args...)
	}
}
