package wechat

import (
	"context"

	"github.com/ArtisanCloud/PowerLibs/v3/logger/contract"
	"github.com/gogf/gf/v2/os/glog"
)

type warpLogger struct {
	ctx context.Context
}

func newLoggerWithContext(ctx context.Context) *warpLogger {
	return &warpLogger{ctx: ctx}
}

func (l *warpLogger) WithContext(ctx context.Context) contract.LoggerInterface {
	l.ctx = ctx
	return l
}

func (l *warpLogger) Debug(msg string, v ...any) {
	glog.Debug(l.ctx, append([]any{msg}, v...)...)
}

func (l *warpLogger) Info(msg string, v ...any) {
	glog.Info(l.ctx, append([]any{msg}, v...)...)
}

func (l *warpLogger) Warn(msg string, v ...any) {
	glog.Warning(l.ctx, append([]any{msg}, v...)...)
}

func (l *warpLogger) Error(msg string, v ...any) {
	glog.Error(l.ctx, append([]any{msg}, v...)...)
}

func (l *warpLogger) Panic(msg string, v ...any) {
	glog.Panic(l.ctx, append([]any{msg}, v...)...)
}

func (l *warpLogger) Fatal(msg string, v ...any) {
	glog.Fatal(l.ctx, append([]any{msg}, v...)...)
}

func (l *warpLogger) DebugF(format string, args ...any) {
	glog.Debugf(l.ctx, format, args...)
}

func (l *warpLogger) InfoF(format string, args ...any) {
	glog.Infof(l.ctx, format, args...)
}

func (l *warpLogger) WarnF(format string, args ...any) {
	glog.Warningf(l.ctx, format, args...)
}

func (l *warpLogger) ErrorF(format string, args ...any) {
	glog.Errorf(l.ctx, format, args...)
}

func (l *warpLogger) PanicF(format string, args ...any) {
	glog.Panicf(l.ctx, format, args...)
}

func (l *warpLogger) FatalF(format string, args ...any) {
	glog.Fatalf(l.ctx, format, args...)
}
