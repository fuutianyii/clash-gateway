package sys

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var logFile *os.File

func logPath() string {
	exe, err := os.Executable()
	if err != nil {
		return "clash-gateway.log"
	}
	return filepath.Join(filepath.Dir(exe), "clash-gateway.log")
}

func openLog() {
	if logFile != nil {
		return
	}
	f, err := os.OpenFile(logPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	logFile = f
}

// Log writes a timestamped message to the log file.
// module is the package or component name (e.g. "engine", "sys").
func Log(module, format string, args ...interface{}) {
	openLog()
	if logFile == nil {
		return
	}
	ts := time.Now().Format("2006-01-02 15:04:05")
	msg := fmt.Sprintf(format, args...)
	line := fmt.Sprintf("%s [%s] %s\n", ts, module, msg)
	logFile.WriteString(line)
}

// LogError logs an error with context.
func LogError(module, operation string, err error) {
	Log(module, "%s: ERROR: %v", operation, err)
}

// LogOK logs a successful operation.
func LogOK(module, operation string) {
	Log(module, "%s: OK", operation)
}

// LogInfo logs an informational message.
func LogInfo(module, format string, args ...interface{}) {
	Log(module, format, args...)
}
