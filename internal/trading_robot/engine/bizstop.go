package engine

import "fmt"

// BizStop — типизированный бизнес-стоп движка (R5.22, AC-ERR.2/EDGE.6, constraints bizstop).
//
// Живёт в пакете engine (а не supervisor), т.к. его генерирует движок, а supervisor уже импортирует
// engine (для Engine) — иначе возник бы цикл импортов. Supervisor распознаёт его через
// errors.As(err, &engine.BizStop{}).
//
// Единственный вид — последний день обращения фьючерса (last_day): движок завершается корректно
// (закрытие позиции + признаки), а не крахом и не штатным стопом по отмене ctx.
// Супервизор классифицирует его ПЕРВЫМ шагом (до ветки «значение → краш»): финализируется как
// `stopped` БЕЗ авто-рестарта.
//
// Отдельного бизнес-стопа «закрытие канала цен» НЕТ: реальная потеря цен обрабатывается через onLost
// провайдера (reason lost), а не как типизированный стоп движка. Ветка `prices channel closed` в движке —
// самозакрытие канала в собственном defer, не исключительное событие.
//
// Ошибка реализует error. pkg/errors v0.9.1 реализует Unwrap(), поэтому errors.As пронзает обёртки
// errors.Wrap.
type BizStop struct {
	// Symbol — торговый инструмент (символ робота), для логов/атрибуции при классификации.
	Symbol string
}

// Error реализует интерфейс error.
func (b *BizStop) Error() string {
	return fmt.Sprintf("business stop: last day of security %s appeal", b.Symbol)
}
