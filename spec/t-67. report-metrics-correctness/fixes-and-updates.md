cycle_id: COR-002
state: CLOSED
fixes: [FIX-010]
scope: "Закрепить обязательный GenerateKey у всех поддерживаемых execution config и продолжить task-1.2 в согласованных границах t-67."
approval: "2026-10-07, пользователь: «добавь требование»; уточнение: все конфиги должны поддерживать GenerateKey, обход генератора запрещён."

| FIX-ID | Источник | Результат | Impact | Task/evidence | Статус |
|---|---|---|---|---|---|
| FIX-010 | SCR-010 и уточнение пользователя 2026-10-07 | Каждый supported config реализует и вызывает GenerateKey до cache/TS; nil params дополняются metric metadata только после вызова; user key остаётся неизменным. | REQ-CONF-003, AC-CONF-003, CON-CONF-001, plan task-1.2 | Независимая spec verification PASS; implementation T67-1.2-002 PASS; итоговая проверка T67-P6-003 PASS (`final-verification.md`) | CLOSED |
