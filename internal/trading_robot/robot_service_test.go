package trading_robot

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// TestIsStopStatus — классификация статусов для EnsureRunning (seed).
// Невосстанавливаемые («не следует запускать»): ручной стоп/ошибка. ВОССТАНАВЛИВАЕМЫЕ через
// перезапуск рантайма — НЕ stop-статусы (в т.ч. terminated: процессный stоп по сигналу, seed вернёт
// его в running через CreateOrGetByName). Это ключевое свойство дизайна: stopped → не воскрешается,
// terminated → воскрешается.
func TestIsStopStatus(t *testing.T) {
	cases := []struct {
		name   string
		status store.RobotStatus
		want   bool
	}{
		{"ручной стоп не воскрешается", store.RobotStatusStopped, true},
		{"ошибка не воскрешается", store.RobotStatusError, true},
		{"pending_stop не воскрешается", store.RobotStatusPendingStop, true},

		{"running запускается (не stop)", store.RobotStatusRunning, false},
		{"terminated восстанавливается (не stop)", store.RobotStatusTerminated, false},
		{"пустой статус проходит к CreateOrGetByName", store.RobotStatus(""), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equalf(t, tc.want, isStopStatus(tc.status), "isStopStatus(%q)", tc.status)
		})
	}
}
