package debug

import (
	"fmt"
	"os"
	"sync"
)

var (
	enabled     bool
	enabledOnce sync.Once
	MessageFunc func(string) // функция для добавления сообщения в UI
)

// IsEnabled returns true if debug mode is enabled via ENABLE_DEBUG env var
func IsEnabled() bool {
	enabledOnce.Do(func() {
		enabled = os.Getenv("ENABLE_DEBUG") == "true"
	})
	return enabled
}

// Log logs message if debug mode is enabled
func Log(format string, args ...interface{}) {
	if IsEnabled() {
		go func() {
			msg := fmt.Sprintf("[DEBUG] "+format, args...)
			if MessageFunc != nil {
				MessageFunc(msg)
			}
		}()
	}
}

// SetMessageFunc устанавливает функцию для отправки сообщений в UI
func SetMessageFunc(fn func(string)) {
	MessageFunc = fn
}
