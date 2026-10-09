# ST-FINAL — проверка итогового пакета

EV-RECONCILE-001 / VAL-RECONCILE: PASS. Полные ADDED/REMOVED, родители и итоговое дерево —
reconcile.json; B-T.patch/process-B-T.zip. Все три SHA ACCOUNTED, нет runtime/spec-behavior delta.
Модель 32 сценариев — EV-RECONCILE-MODEL-001, check_models.py/model-result.json.
Механизм защиты Git не менялся: EV-GIT-001 и git-safety-result.json повторно используются
в пределах изолированной проверки CAS/ff-only/WIP/восстановления факта, без новой поставки.

EV-PACKAGE-002 / VAL-PACKAGE: PASS static после структурной проверки и review.md.
18 доменов, 299 нормативных ID, 102 GAP. 41 указатель сохраняет исходные тела docs/skills.
Снимки источников и кандидатов доступны. 12 кандидатов совпадают с доменными checked.zip;
6 имеют только нормализацию CON ID/ссылок, проверенную в текущем проходе. B/T поведение одинаково.
Состав и отделение WIP — package-manifest.json, package.zip, overlay-on-T.zip.
Публикационный индекс и шапки проверены в publication-preview.zip; сейчас не применены.

EV-OBS-002 / VAL-DOMAIN-OBSERVABILITY: PASS static, уточнение ID/архивных источников — obs-supplement.md.
Все остальные доменные validations повторно используются с конкретными checkpoint_phase-3…20;
результат актуален на T по равенству исходников/зависимостей, а не только совпадению HEAD.

Runtime/build/race/DB/network/live NOT_RUN. Это проверка документарной поставки.
Коммиты, ref update, stash pop и публикация не выполнялись.
