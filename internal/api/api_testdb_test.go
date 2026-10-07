package api

import (
	"database/sql"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func apiTestDB(t *testing.T) string {
	t.Helper()

	baseURL, err := url.Parse(testdb.URL(t))
	if err != nil || baseURL.Host == "" {
		t.Fatalf("API test database requires a PostgreSQL URL")
	}

	name := "api_t67_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	adminURL := *baseURL
	adminURL.Path = "/postgres"
	admin, err := sql.Open("postgres", adminURL.String())
	if err != nil {
		t.Fatalf("open test database admin connection: %v", err)
	}
	t.Cleanup(func() {
		if err := admin.Close(); err != nil {
			t.Errorf("close test database admin connection: %v", err)
		}
	})
	if err := admin.Ping(); err != nil {
		t.Fatalf("ping test database admin connection: %v", err)
	}
	if _, err := admin.Exec(`CREATE DATABASE "` + name + `"`); err != nil {
		t.Fatalf("create temporary API test database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(`DROP DATABASE "` + name + `" WITH (FORCE)`); err != nil {
			t.Errorf("drop temporary API test database: %v", err)
		}
	})

	fixtureURL := *baseURL
	fixtureURL.Path = "/" + name
	migrationsPath, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatalf("resolve migration directory: %v", err)
	}
	goose, err := exec.LookPath("goose")
	if err != nil {
		t.Fatalf("find goose migration tool: %v", err)
	}
	output, err := exec.Command(goose, "-dir", migrationsPath, "postgres", fixtureURL.String(), "up").CombinedOutput()
	if err != nil {
		t.Fatalf("migrate temporary API test database: %v\n%s", err, output)
	}
	return fixtureURL.String()
}
