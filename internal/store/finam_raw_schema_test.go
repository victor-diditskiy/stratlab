package store

import (
	"database/sql"
	"testing"

	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func isolatedRawSchema(t *testing.T) *sql.DB { t.Helper(); return testdb.RawTradeDB(t) }
