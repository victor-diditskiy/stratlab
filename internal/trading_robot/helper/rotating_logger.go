package helper

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// LogConfig — параметры логгера робота с ротацией (R5, AC-HAPPY.12).
type LogConfig struct {
	FilePath   string // путь к файлу лога (per-robot)
	MaxSizeMB  int    // максимальный размер файла в МБ до ротации
	MaxBackups int    // количество хранимых бэкапов
	MaxAgeDays int    // срок хранения в днях
	Compress   bool   // сжимать ротируемые файлы
	Level      zapcore.Level
}

// DefaultLogConfig возвращает конфигурацию ротации Логгер по умолчанию.
func DefaultLogConfig(robotName string) LogConfig {
	return LogConfig{
		FilePath:   "logs/" + robotName + ".log",
		MaxSizeMB:  50,
		MaxBackups: 5,
		MaxAgeDays: 14,
		Compress:   true,
		Level:      zapcore.DebugLevel,
	}
}

// NewRobotLogger создаёт zap.Logger с мультивыводом (stdout + файл) и ротацией файла.
// Формат — структурированный JSON; per-robot использует отдельный lumberjack.Logger (R5.1/5.2).
func NewRobotLogger(cfg LogConfig) (*zap.Logger, error) {
	encCfg := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		MessageKey:     "message",
		CallerKey:      "caller",
		StacktraceKey:  "stacktrace",
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
	encoder := zapcore.NewJSONEncoder(encCfg)

	// Ротация файла через lumberjack (размер/бэкапы/возраст/сжатие)
	lj := &lumberjack.Logger{
		Filename:   cfg.FilePath,
		MaxSize:    cfg.MaxSizeMB,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAgeDays,
		Compress:   cfg.Compress,
	}

	// Мультивывод: stdout + файл — без задвоения/потери (zap пишет одну запись в оба через MultiWriteSyncer)
	sync := zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout), zapcore.AddSync(lj))

	core := zapcore.NewCore(encoder, sync, cfg.Level)
	logger := zap.New(core, zap.AddCaller())
	return logger, nil
}
