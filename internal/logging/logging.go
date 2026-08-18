package logging

import (
	"encoding/json"
	"io"
	"log"
	"time"
)

// Logger 结构化 JSON 日志。
type Logger struct {
	logger *log.Logger
}

func NewJSONLogger(out io.Writer) *Logger {
	return &Logger{logger: log.New(out, "", 0)}
}

func (l *Logger) log(level, msg string, fields ...interface{}) {
	entry := map[string]interface{}{
		"time":    time.Now().UTC().Format(time.RFC3339),
		"level":   level,
		"message": msg,
	}
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			entry[fields[i].(string)] = fields[i+1]
		}
	}
	data, _ := json.Marshal(entry)
	l.logger.Println(string(data))
}

func (l *Logger) Info(msg string, fields ...interface{})  { l.log("info", msg, fields...) }
func (l *Logger) Error(msg string, fields ...interface{}) { l.log("error", msg, fields...) }
func (l *Logger) Warn(msg string, fields ...interface{})  { l.log("warn", msg, fields...) }
func (l *Logger) Debug(msg string, fields ...interface{}) { l.log("debug", msg, fields...) }
func (l *Logger) Fatal(msg string, fields ...interface{}) { l.log("fatal", msg, fields...); log.Fatal(msg) }
