-- +goose Up
-- +goose StatementBegin

UPDATE securities SET emitent_full_name = 'Публичное акционерное общетие "Группа Черкизово"', registry_number = '1-02-10797-A' WHERE trade_code = 'AGRO';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Башинформсвязь"', registry_number = '1-01-00011-A' WHERE trade_code = 'BISV';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Челябинский трубопрокатный завод"', registry_number = '1-01-00182-A' WHERE trade_code = 'CHEP';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Дорогобуж"', registry_number = '1-01-00201-A' WHERE trade_code = 'DGBZ';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общетельство "Детский мир"', registry_number = '1-01-06109-A' WHERE trade_code = 'DSKY';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "ЭЛ5-Энерго"', registry_number = '1-01-50077-A' WHERE trade_code = 'ENRU';

UPDATE securities SET emitent_full_name = 'Evercore Inc.', registry_number = NULL WHERE trade_code = 'EVR';

UPDATE securities SET emitent_full_name = 'X5 Retail Group N.V.', registry_number = NULL WHERE trade_code = 'FIVE';

UPDATE securities SET emitent_full_name = 'Fix Price Group PLC', registry_number = NULL WHERE trade_code = 'FIXP';

UPDATE securities SET emitent_full_name = 'Globaltrans Investment PLC', registry_number = NULL WHERE trade_code = 'GLTR';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Городские Инновационные Технологии"', registry_number = '1-01-05280-D' WHERE trade_code = 'GRNT';

UPDATE securities SET emitent_full_name = 'HeadHunter Group PLC', registry_number = NULL WHERE trade_code = 'HHRU';

UPDATE securities SET emitent_full_name = 'HMS Hydraulic Machines & Systems Group PLC', registry_number = NULL WHERE trade_code = 'HMSG';

UPDATE securities SET emitent_full_name = 'Ingredion Incorporated', registry_number = NULL WHERE trade_code = 'INGR';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Институт Стволовых Клеток Человека"', registry_number = '1-01-08902-A' WHERE trade_code = 'ISKJ';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Московская кондитерская фабрика ''Красный Октябрь''"', registry_number = '2-01-00060-A' WHERE trade_code = 'KROTP';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Россети Кубань"', registry_number = '1-02-00063-A' WHERE trade_code = 'KUBE';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Краснокамский завод металлических сеток"', registry_number = '1-01-30792-D' WHERE trade_code = 'KZMS';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Морион"', registry_number = '1-01-30493-D' WHERE trade_code = 'MORI';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Новороссийское морское пароходство"', registry_number = '1-03-00103-A' WHERE trade_code = 'NOMP';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Новошип"', registry_number = '2-03-00103-A' WHERE trade_code = 'NOMPP';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "НПО ''Физика''"', registry_number = '1-02-05481-A' WHERE trade_code = 'NPOF';

UPDATE securities SET emitent_full_name = 'Polymetal International PLC', registry_number = NULL WHERE trade_code = 'POLY';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "РОСБАНК"', registry_number = '10102272B' WHERE trade_code = 'ROSB';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Россети"', registry_number = '1-01-55385-E' WHERE trade_code = 'RSTI';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Россети"', registry_number = '2-01-55385-E' WHERE trade_code = 'RSTIP';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Саратовнефтегаз"', registry_number = '1-01-00356-P' WHERE trade_code = 'SBEN';

UPDATE securities SET emitent_full_name = 'Акционерное общество "Новосибирскэнергосбыт"', registry_number = NULL WHERE trade_code = 'SBENP';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Айс Стим Рус"', registry_number = '1-01-00037-A' WHERE trade_code = 'SIBG';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "ТрансКонтейнер"', registry_number = '1-01-55194-E' WHERE trade_code = 'TRCN';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Удмуртнефть"', registry_number = '1-01-00306-A' WHERE trade_code = 'UDMN';

UPDATE securities SET emitent_full_name = 'Публичное акционерное общество "Волжская территориальная генерирующая компания"', registry_number = '1-01-55113-E' WHERE trade_code = 'VTGK';

UPDATE securities SET emitent_full_name = 'Банк "Возрождение" (публичное акционерное общество)', registry_number = '20201439B' WHERE trade_code = 'VZRZP';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd