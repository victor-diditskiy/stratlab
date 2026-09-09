package helper

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// TestNewRobotLogger_MultiWriteFileAndStdout проверяет мультивывод (stdout + файл)
// и JSON-формат записи (AC-HAPPY.12) — запись присутствует и в stdout, и в файле, без потери.
func TestNewRobotLogger_MultiWriteFileAndStdout(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "robot.log")

	cfg := LogConfig{
		FilePath:   file,
		MaxSizeMB:  5,
		MaxBackups: 3,
		MaxAgeDays: 7,
		Compress:   true,
		Level:      zapcore.InfoLevel,
	}

	// Перехватываем stdout
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()

	logger, err := NewRobotLogger(cfg)
	require.NoError(t, err)

	msg := "test-message-for-rotation"
	logger.Info(msg)
	_ = logger.Sync()

	// Возвращаем stdout и читаем перехваченный вывод
	_ = w.Close()
	os.Stdout = oldStdout
	stdoutData, _ := io.ReadAll(r)

	// Запись в файле — JSON
	fileData, err := os.ReadFile(file)
	require.NoError(t, err, "лог-файл должен быть создан")
	require.Contains(t, string(fileData), msg)
	require.Contains(t, string(fileData), `"message":"`+msg+`"`, "запись в файле должна быть JSON")
	require.Contains(t, string(fileData), `"level":"info"`)

	// Запись в stdout — тоже JSON, без потери/задвоения
	require.Contains(t, string(stdoutData), `"message":"`+msg+`"`, "запись в stdout должна быть JSON")
}

// TestNewRobotLogger_MultipleMessages проверяет отсутствие задвоения: N сообщений → N записей в файле.
func TestNewRobotLogger_MultipleMessages(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "robot.log")

	logger, err := NewRobotLogger(LogConfig{FilePath: file, Level: zapcore.InfoLevel})
	require.NoError(t, err)

	const n = 5
	for i := 0; i < n; i++ {
		logger.Info("msg")
	}
	_ = logger.Sync()

	logger.Info("dst-msg")
	_ = logger.Sync()

	data, err := os.ReadFile(file)
	require.NoError(t, err)
	lines := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) != "" {
			lines++
		}
	}
	assert.Equal(t, n+1, lines, "каждое сообщение пишется ровно один раз (без задвоения)")
}

// TestNewRobotLogger_FieldOrder проверяет фиксированный порядок полей лог-записи (orderedCore):
// ts, level, robot_id, run_id, request_id, остальные поля, caller, message.
// robot_id/request_id добавляются в тесте ПОСЛЕ run_id/symbol — проверяет и приоритет, и With-поля.
func TestNewRobotLogger_FieldOrder(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "robot.log")

	logger, err := NewRobotLogger(LogConfig{FilePath: file, Level: zapcore.InfoLevel})
	require.NoError(t, err)

	logger = logger.With(
		zap.String("run_id", "run-42"),
		zap.String("symbol", "SBER"),
	)
	logger.Info("hello-order",
		zap.String("request_id", "req-7"),
		zap.String("robot_id", "robot-1"),
		zap.String("side", "buy"),
	)
	_ = logger.Sync()

	f, err := os.Open(file)
	require.NoError(t, err)
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	require.True(t, sc.Scan(), "лог-файл должен содержать запись")
	line := sc.Text()

	// Порядок ключей — по порядку появления в JSON.
	dec := json.NewDecoder(strings.NewReader(line))
	tok, err := dec.Token()
	require.NoError(t, err)
	require.Equal(t, json.Delim('{'), tok, "запись должна быть JSON-объектом")

	var keys []string
	for dec.More() {
		keyTok, err := dec.Token()
		require.NoError(t, err)
		key := keyTok.(string)
		keys = append(keys, key)
		// пропускаем значение
		_, err = dec.Token()
		require.NoError(t, err)
	}
	assert.Equal(t, []string{
		"ts", "level",
		"robot_id", "run_id", "request_id",
		"symbol", "side",
		"caller", "message",
	}, keys, "порядок полей должен быть: ts, level, robot_id, run_id, request_id, остальные, caller, message")
}
