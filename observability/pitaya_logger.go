package observability

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/topfreegames/pitaya/v2/logger"
	"github.com/topfreegames/pitaya/v2/logger/interfaces"
)

var installPitayaLogger sync.Once

// UsePitayaLogger 应在设置进程默认 slog 后、启动服务前调用，让 Pitaya 使用同一份输出配置。
func UsePitayaLogger() {
	installPitayaLogger.Do(func() {
		logger.SetLogger(newPitayaLogger(slog.Default()))
	})
}

// pitayaLogger 把 Pitaya 的调用交给当前项目的日志处理器，字段、输出位置和级别共用一份配置。
type pitayaLogger struct {
	logger *slog.Logger
}

func newPitayaLogger(logger *slog.Logger) interfaces.Logger {
	return &pitayaLogger{logger: logger.With("component", "pitaya")}
}

func (l *pitayaLogger) GetInternalLogger() any { return l.logger }

func (l *pitayaLogger) WithField(key string, value any) interfaces.Logger {
	return &pitayaLogger{logger: l.logger.With(pitayaAttr(key, value))}
}

func (l *pitayaLogger) WithFields(fields map[string]any) interfaces.Logger {
	attrs := make([]slog.Attr, 0, len(fields))
	for key, value := range fields {
		attrs = append(attrs, pitayaAttr(key, value))
	}
	return &pitayaLogger{logger: slog.New(l.logger.Handler().WithAttrs(attrs))}
}

func (l *pitayaLogger) WithError(err error) interfaces.Logger {
	return l.WithField("error", err)
}

func pitayaAttr(key string, value any) slog.Attr {
	switch strings.ToLower(key) {
	case "requestid":
		key = "request_id"
	case "data", "payload", "body", "credential", "credentials", "password", "nats_password",
		"token", "access_token", "refresh_token", "secret", "ticket", "authorization", "api_key":
		value = "[REDACTED]"
	}
	return slog.Any(key, value)
}

type pitayaPrintMode uint8

const (
	pitayaPrint pitayaPrintMode = iota
	pitayaPrintf
	pitayaPrintln
)

// Pitaya v2.11.24 的这些日志直接把协议正文拼进消息，须在格式化前处理，不能只过滤结构化字段。
func pitayaMessage(mode pitayaPrintMode, format string, args []any) string {
	if mode == pitayaPrintf {
		switch format {
		case "SID=%d, Data=%s", "Type=Push, ID=%d, UID=%s, Route=%s, Data=%+v",
			"Type=Response, ID=%d, MID=%d, Data=%+v", "Type=Broadcast Route=%s, Data=%+v",
			"Type=PushToUsers Route=%s, Data=%+v, SvType=%s, #Users=%d", "sending push to user %s: %v",
			"%s Got response: %+v", "Data=%s, Error=%s", "Erro decode error data: %s",
			"not expected data: %s", "error decode data: %s":
			return "Pitaya message body redacted"
		case "panic - pitaya/dispatch: methodName=%s panicData=%v stackTrace=%s":
			if len(args) == 3 {
				return fmt.Sprintf("Pitaya method %s panicked; stack: %s", args[0], args[2])
			}
		}
		return fmt.Sprintf(format, args...)
	}
	if len(args) > 0 {
		if text, ok := args[0].(string); ok && (text == "got handshake from sv, data: %v" || text == "got data: %s") {
			return "Pitaya message body redacted"
		}
	}
	if mode == pitayaPrintln {
		return strings.TrimSuffix(fmt.Sprintln(args...), "\n")
	}
	return fmt.Sprint(args...)
}

func (l *pitayaLogger) write(level slog.Level, mode pitayaPrintMode, format string, args []any) string {
	ctx := context.Background()
	if !l.logger.Enabled(ctx, level) {
		return "Pitaya log entry filtered"
	}
	msg := pitayaMessage(mode, format, args)
	var pc [1]uintptr
	// 跳过 runtime.Callers、本方法和 Infof 等入口，让 log.source 指向 Pitaya 的实际调用位置。
	runtime.Callers(3, pc[:])
	record := slog.NewRecord(time.Now(), level, msg, pc[0])
	_ = l.logger.Handler().Handle(ctx, record)
	return msg
}

func (l *pitayaLogger) Debug(args ...any) {
	l.write(slog.LevelDebug, pitayaPrint, "", args)
}

func (l *pitayaLogger) Debugf(format string, args ...any) {
	l.write(slog.LevelDebug, pitayaPrintf, format, args)
}

func (l *pitayaLogger) Debugln(args ...any) {
	l.write(slog.LevelDebug, pitayaPrintln, "", args)
}

func (l *pitayaLogger) Info(args ...any) {
	l.write(slog.LevelInfo, pitayaPrint, "", args)
}

func (l *pitayaLogger) Infof(format string, args ...any) {
	l.write(slog.LevelInfo, pitayaPrintf, format, args)
}

func (l *pitayaLogger) Infoln(args ...any) {
	l.write(slog.LevelInfo, pitayaPrintln, "", args)
}

func (l *pitayaLogger) Warn(args ...any) {
	l.write(slog.LevelWarn, pitayaPrint, "", args)
}

func (l *pitayaLogger) Warnf(format string, args ...any) {
	l.write(slog.LevelWarn, pitayaPrintf, format, args)
}

func (l *pitayaLogger) Warnln(args ...any) {
	l.write(slog.LevelWarn, pitayaPrintln, "", args)
}

func (l *pitayaLogger) Error(args ...any) {
	l.write(slog.LevelError, pitayaPrint, "", args)
}

func (l *pitayaLogger) Errorf(format string, args ...any) {
	l.write(slog.LevelError, pitayaPrintf, format, args)
}

func (l *pitayaLogger) Errorln(args ...any) {
	l.write(slog.LevelError, pitayaPrintln, "", args)
}

func (l *pitayaLogger) Fatal(args ...any) {
	l.write(slog.LevelError, pitayaPrint, "", args)
	os.Exit(1)
}

func (l *pitayaLogger) Fatalf(format string, args ...any) {
	l.write(slog.LevelError, pitayaPrintf, format, args)
	os.Exit(1)
}

func (l *pitayaLogger) Fatalln(args ...any) {
	l.write(slog.LevelError, pitayaPrintln, "", args)
	os.Exit(1)
}

func (l *pitayaLogger) Panic(args ...any) {
	panic(l.write(slog.LevelError, pitayaPrint, "", args))
}

func (l *pitayaLogger) Panicf(format string, args ...any) {
	panic(l.write(slog.LevelError, pitayaPrintf, format, args))
}

func (l *pitayaLogger) Panicln(args ...any) {
	panic(l.write(slog.LevelError, pitayaPrintln, "", args))
}
