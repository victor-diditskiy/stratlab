// Package testdb — страховка интеграционных тестов от запуска на ОСНОВНОЙ БД.
//
// Интеграционные store/робот-тесты выполняют реальные INSERT/DELETE (cleanup пишет `DELETE FROM robots`
// и т.п.). Запуск их на рабочей БД `shares_analyzer` (данные бектестов: deals/reports/position_events)
// уничтожил бы данные. URL(t) — единственный допустимый способ получить TEST_DATABASE_URL в
// интеграционном хелпере: пустая переменная → t.Skip, имя БД `shares_analyzer` или не *_test → t.Fatal
// (fail-fast ДО первого обращения к БД).
package testdb

import (
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
)

// URL возвращает TEST_DATABASE_URL для интеграционного теста после fail-fast проверки имени БД.
func URL(t testing.TB) string {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}
	dbname := dbNameOf(dsn)
	if dbname == "shares_analyzer" {
		t.Fatalf("КРИТИЧНО: интеграционные тесты ЗАПРЕЩЕНО запускать на основной БД %q (данные бектестов удаляются через cleanup)", dbname)
	}
	if dbname == "" {
		t.Fatalf("не удалось определить имя БД из TEST_DATABASE_URL=%q", dsn)
	}
	if !strings.HasSuffix(dbname, "_test") {
		t.Fatalf("интеграционные тесты — ТОЛЬКО на БД с суффиксом _test; задана БД %q", dbname)
	}
	return dsn
}

// dbNameOf извлекает имя БД из DSN (URL-форма `postgresql://host:port/db?params` либо keyword-форма
// `dbname=...`); "" если определить не удалось.
func dbNameOf(dsn string) string {
	if u, err := url.Parse(dsn); err == nil && u.Hostname() != "" {
		name := strings.TrimPrefix(u.Path, "/")
		if name != "" {
			return name
		}
	}
	if m := realmDBName.FindStringSubmatch(dsn); m != nil {
		return m[1]
	}
	return ""
}

var realmDBName = regexp.MustCompile(`(?:^|[\s;])dbname=([^\s;]+)`)
