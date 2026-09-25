// startup_retry.go — параметры терпеливого старта движка (t-45, аномалия logs6 №1).
//
// Проблема: стартовые gRPC-вызовы к брокеру (getHistory / GetTime) выполнялись одноразово; транзиентный
// флаг брокера (Unavailable/DeadlineExceeded/Canceled) сразу валил движок → краш → каскад авто-рестартов
// → сжигание restart-backoff → парковка робота в error (см. анализ `robot terminated crash: failed to
// get history/broker time`). Решение — ретрай с экспоненциальным backoff в пределах ограниченного окна
// терпения: движок переживает кратковременную недоступность брокера.
//
// Сам ретрай (категоризация транзиентного + экспоненциальный backoff) вынесен в общий пакет
// brokerretry (t-34, task-5.0): им же пользуется восстановление заявок/трейдов. Здесь живут только
// параметры окна терпения старта движка.
package engine

import "time"

// Окно терпения старта: максимум попыток, экспоненциальный backoff (300ms→×2, cap 8s). Бюджет на вызов
// ~15-20s — терпим кратковременный флаг брокера, не растягиваем graceful shutdown.
const (
	engineStartupMaxAttempts = 6
	engineStartupBackoffBase = 300 * time.Millisecond
	engineStartupBackoffCap  = 8 * time.Second
)
