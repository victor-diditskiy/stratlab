# Критерии приёмки: Персистентное сохранение сделок (t-16)

## Happy path

### AC-HAPPY.1 Создание нового Execution
КОГДА запускается прогон ТС с уникальным конфигом
ТОГДА создаётся новая запись в trading_system_executions со status="running"
ДОЛЖЕН сгенерированный idempotency_key соответствовать формату `key1=val1;key2=val2`
Тест: integration

### AC-HAPPY.2 Сохранение сделок
КОГДА прогон ТС успешно завершается
ТОГДА все сделки сохраняются в таблицу deals с ссылкой на execution_id
ДОЛЖЕН каждый deal иметь корректный execution_id
Тест: integration

### AC-HAPPY.3 Обновление статуса Execution
КОГДА прогон ТС завершается (успешно или с ошибкой)
ТОГДА обновляется запись в trading_system_executions
ДОЛЖЕН status = "completed" при успехе, "failed" при ошибке
ДОЛЖЕН total_deals = COUNT(deals), profit_rel = SUM(deals.profit)
Тест: integration

### AC-HAPPY.4 Повторный запуск completed execution
КОГДА запускается прогон с idempotency_key, который уже имеет status="completed"
ТОГДА возвращаются существующие сделки из БД
ДОЛЖЕН быть запрос к БД для получения сделок по execution_id
Тест: integration

## Edge cases

### AC-EDGE.1 Пустой список сделок
КОГДА прогон ТС завершается без сделок
ТОГДА создаётся запись в trading_system_executions с total_deals=0
ДОЛЖЕН быть корректный статус "completed" с нулевыми значениями
Тест: integration

### AC-EDGE.2 Nil-значения в конфиге
КОГДА генерируется idempotency_key из конфига с nil-полями
ТОГДА nil-поля пропускаются в ключе
ДОЛЖЕН сгенерированный ключ не содержать nil-значения
Тест: unit

## Ошибки

### AC-ERR.1 Запуск уже running execution
КОГДА запускается прогон с idempotency_key, который уже имеет status="running"
ТОГДА возвращается ошибка "execution already in progress"
ДОЛЖЕН быть возврат ошибки без создания дубликата
Тест: integration

### AC-ERR.2 Ошибка сохранения сделок
КОГДА при сохранении сделок возникает ошибка БД
ТОГДА статус execution обновляется на "failed"
ДОЛЖЕН быть записан в лог факт ошибки
Тест: integration

## Skills для impl-агента

- core/code-style — всегда
- core/testing — всегда
- domain/store — для работы с PostgreSQL
- domain/momentum — для интеграции в MomentumTS