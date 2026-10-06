# Контракт интеграции t-41 с t-50

Назначение: связь между нормативными requirements/AC t-41 и контрактом t-50; новые пункты ожидают независимого SPEC-03.

## Граница поставки

t-50 планирует принять account catch-up/readiness boundary независимо от production lifecycle t-41. Plan r3 проверяет потребителя через test double generation publisher, который передаёт полную immutable identity и может сменить subscription generation без смены transport generation. Это подтвердит fencing в потребителе t-50, но не будет evidence реализации runtime owner t-41.

t-41 отдельно реализует и проверяет фактическое создание/публикацию auth, transport и subscription generations, привязку identity к каждому stream handle и вызов t-50 catch-up после account stream cutover. При интеграционной приёмке t-41 должны быть подтверждены AC-DATA-004—006, AC-CONC-009 и AC-REC-004/010/011 по реальному production graph.

## Контракт потребителя t-50

- t-50 принимает полную identity от внешнего владельца и не создаёт поколения самостоятельно.
- Production publisher начинает все три generation counter с ненулевого значения; default/нулевая identity означает, что runtime ещё не готов.
- Изменение любой части identity отзывает freshness старого Account frame и делает результат catch-up старой identity непригодным для readiness.
- Readiness требует одновременно успешного Order/Trade apply результата и live Account frame apply ack текущей полной identity.
- Unary `GetAccount`, успешный transport probe и тестовая подстановка identity не доказывают production generation lifecycle.

Нормативная дельта runtime wiring описана в `REQ-REC-010` и `AC-REC-011`; до независимого SPEC-03 она остаётся draft.

## Порядок приёмки

Контракт t-50 может быть принят раньше runtime t-41. После реализации t-41 остаётся обязательной интеграционная проверка фактического owner→stream handle→t-50 consumer пути; её результат относится к t-41 и не переписывает evidence компонентной приёмки t-50.
