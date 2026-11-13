# Исходный срез и контрольные сценарии sl-88

Task: phase-1/task-1.1. До извлечения выполнены TestFuturesSimple* и
TestFuturesUniversalClassic*: PASS. Команда и исходный срез с WIP — E88-BASE в status.md.
Oracle входов/выходов, комиссии и капитала закреплены прежними tests в
internal/trading_system/futures_simple_execution_test.go и futures_universal_classic_test.go.
База торговых алгоритмов: d2a9717; исходный Classic происходит из rename c845147.

Контрольный MA fixture: 100,100,110,120,90,80; long 110→90 (9 контрактов, -180),
затем short 90→80 (9 контрактов, +90), без комиссии. Прогрев 2 прошлых свечи.
Контрольный дневной fixture: SMA-5 100→108, коэффициент .08, long с 09:11 по 09:20
(110→120, 9 контрактов, +90), без комиссии; стратегия в metadata version=1.
Дневной oracle дополнен в task-2.1 до приёмки адаптера. Полные проверенные тесты и
источники доступны в E88 evidence; этот документ не выдаёт исходный lint FAIL за PASS.
