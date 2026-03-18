package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Level 日志级别
type Level int

const (
	DEBUG Level = iota
	INFO
	WARNING
	ERROR
)

var levelNames = map[Level]string{
	DEBUG:   "DEBUG",
	INFO:    "INFO",
	WARNING: "WARNING",
	ERROR:   "ERROR",
}

// Logger 全局日志器
type Logger struct {
	mu      sync.Mutex
	level   Level
	file    *os.File
	logger  *log.Logger
	writers []io.Writer
}

var globalLogger *Logger

// Init 初始化日志系统
func Init(logPath string, levelStr string) error {
	l := &Logger{}

	switch levelStr {
	case "DEBUG":
		l.level = DEBUG
	case "WARNING":
		l.level = WARNING
	case "ERROR":
		l.level = ERROR
	default:
		l.level = INFO
	}

	// 确保日志目录存在
	logDir := filepath.Dir(logPath)
	if err := os.MkdirAll(logDir, 0750); err != nil {
		// 如果无法写入日志目录，仅输出到标准输出
		l.writers = []io.Writer{os.Stdout}
		l.logger = log.New(os.Stdout, "", 0)
		globalLogger = l
		Warn("无法创建日志目录 %s，仅输出到终端: %v", logDir, err)
		return nil
	}

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0640)
	if err != nil {
		l.writers = []io.Writer{os.Stdout}
		l.logger = log.New(os.Stdout, "", 0)
		globalLogger = l
		Warn("无法打开日志文件 %s，仅输出到终端: %v", logPath, err)
		return nil
	}

	l.file = f
	multiWriter := io.MultiWriter(os.Stdout, f)
	l.writers = []io.Writer{os.Stdout, f}
	l.logger = log.New(multiWriter, "", 0)
	globalLogger = l
	return nil
}

// Close 关闭日志文件
func Close() {
	if globalLogger != nil && globalLogger.file != nil {
		globalLogger.file.Close()
	}
}

func writeLog(level Level, format string, args ...interface{}) {
	if globalLogger == nil {
		// 未初始化时直接输出到标准输出
		fmt.Printf("[%s] %s %s\n", levelNames[level],
			time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
		return
	}

	if level < globalLogger.level {
		return
	}

	globalLogger.mu.Lock()
	defer globalLogger.mu.Unlock()

	msg := fmt.Sprintf("[%s] %s %s",
		levelNames[level],
		time.Now().Format("2006-01-02 15:04:05"),
		fmt.Sprintf(format, args...))

	globalLogger.logger.Println(msg)
}

// Debug 调试日志
func Debug(format string, args ...interface{}) {
	writeLog(DEBUG, format, args...)
}

// Info 信息日志
func Info(format string, args ...interface{}) {
	writeLog(INFO, format, args...)
}

// Warn 警告日志
func Warn(format string, args ...interface{}) {
	writeLog(WARNING, format, args...)
}

// Error 错误日志
func Error(format string, args ...interface{}) {
	writeLog(ERROR, format, args...)
}
