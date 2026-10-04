// main_test.go — интеграционные тесты хелсчеков (t-26, E.17, AC-HAPPY.6/13, AC-ERR.4):
// /healthz, /readyz, /health/robots в том же mux, что и /metrics. Чистые httptest без реального порта.
package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
)

// healthyProcess — реестр, где все критичные singleton'ы в норме + супервизор жив.
func healthyProcess(t *testing.T) *monitoring.HealthRegistry {
	t.Helper()
	m := monitoring.NewMetrics(nil, nil, "account-1")
	reg := m.NewHealthRegistry("account-1")
	reg.SetProcess(monitoring.ProcessHealth{
		DBUp: true, BrokerOK: true, AsyncAlive: true, BookOK: true, ProviderOK: true, SupervisorAlive: true,
		TradeStreamOK: true, TradeLensOK: true, // t-34, task-6.4: трейд-лента в норме
		AccountStreamOK: true, // t-35, require 16: поток счёта в норме
	})
	return reg
}

func doGET(t *testing.T, mux *http.ServeMux, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// TestHealthz_OK — liveness процесса: супервизор жив → /healthz 200.
func TestHealthz_OK(t *testing.T) {
	reg := healthyProcess(t)
	mux := buildMetricsMux(monitoring.NewMetrics(nil, nil, "account-1"), reg)

	rec := doGET(t, mux, "/healthz")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "ok", rec.Body.String())
}

// TestReadyz_OK_Then503OnDegradation — /readyz 200 в норме; при деградации критичного singleton'а (
// async-bus пал) — 503, при этом /healthz продолжает 200 (живой liveness при не-ready; AC-HAPPY.6/AC-ERR.4).
func TestReadyz_OK_Then503OnDegradation(t *testing.T) {
	reg := healthyProcess(t)
	mux := buildMetricsMux(monitoring.NewMetrics(nil, nil, "account-1"), reg)

	require.Equal(t, http.StatusOK, doGET(t, mux, "/readyz").Code)

	// Деградация singleton'а (async-bus closed) → не ready.
	ph := reg.ProcessSnapshot()
	ph.AsyncAlive = false
	reg.SetProcess(ph)

	assert.Equal(t, http.StatusServiceUnavailable, doGET(t, mux, "/readyz").Code)
	assert.Equal(t, http.StatusOK, doGET(t, mux, "/healthz").Code, "liveness жив при не-ready (AC-HAPPY.6)")
}

// TestHealthz_503WhenLoopDown — супервизор-цикл не поднят → /healthz 503.
func TestHealthz_503WhenLoopDown(t *testing.T) {
	m := monitoring.NewMetrics(nil, nil, "account-1")
	reg := m.NewHealthRegistry("account-1")
	reg.SetProcess(monitoring.ProcessHealth{DBUp: true, BrokerOK: true, AsyncAlive: true, BookOK: true, ProviderOK: true})
	mux := buildMetricsMux(m, reg)

	assert.Equal(t, http.StatusServiceUnavailable, doGET(t, mux, "/healthz").Code)
}

// TestHealthRobots_JSON — /health/robots возвращает JSON per-робот сводок из HealthRegistry.
func TestHealthRobots_JSON(t *testing.T) {
	m := monitoring.NewMetrics(nil, nil, "account-1")
	reg := m.NewHealthRegistry("account-1")
	reg.UpdateRobot(monitoring.HealthRecord{RobotID: "r1", Symbol: "CRU6@RTSX", Phase: "running", Up: true, Ready: true, StalenessSeconds: 3.5})
	mux := buildMetricsMux(m, reg)

	rec := doGET(t, mux, "/health/robots")
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var out []monitoring.HealthRecord
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Len(t, out, 1)
	assert.Equal(t, "r1", out[0].RobotID)
	assert.True(t, out[0].Ready)
}

// TestStartMetricsServer_OccupiedPort_FailsFast — t-30 AC-ERR.3: занятый метрический порт → ошибка
// (fail-fast в main: exit 1), а не продолжение работы без метрик.
func TestStartMetricsServer_OccupiedPort_FailsFast(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	addr := ln.Addr().String()

	reg := healthyProcess(t)
	mux, err := startMetricsServer(zap.NewNop(), monitoring.NewMetrics(nil, nil, "account-1"), reg, addr)
	require.Error(t, err, "занятый порт должен вернуть ошибку (fail-fast)")
	require.Nil(t, mux, "при ошибке bind mux не отдаётся")
}

// TestStartMetricsServer_FreePort_Starts — t-30 AC-ERR.3: свободный порт → старт без ошибки, mux готов.
func TestStartMetricsServer_FreePort_Starts(t *testing.T) {
	reg := healthyProcess(t)
	mux, err := startMetricsServer(zap.NewNop(), monitoring.NewMetrics(nil, nil, "account-1"), reg, "127.0.0.1:0")
	require.NoError(t, err)
	require.NotNil(t, mux, "на свободном порту сервер метрик стартует")
}

func TestT63MainCleanup(t *testing.T) {
	bus := events.NewAsyncBus(context.Background(), zap.NewNop())
	proc := &di.RobotProcess{Logger: zap.NewNop(), AsyncBus: bus}
	proc.Close(context.Background(), time.Second)
	proc.Close(context.Background(), time.Second)
	require.Error(t, bus.RegisterRobot("after-close", "after-close", func(context.Context, *events.StrategySignal) error { return nil }))
}

func TestT63MainBootstrapLoaderFailureStopsBeforeBuild(t *testing.T) {
	loadErr := errors.New("injected ReadDir failure")
	buildContainerCalls := 0
	_, _, _, err := prepareRobotProcess(context.Background(), &di.RobotProcessConfig{AccountID: "account-A"}, processBootstrapDependencies{
		loadConfigs: func(string, string) (trading_robot.RobotConfigSet, error) {
			return trading_robot.RobotConfigSet{}, loadErr
		},
		buildContainer: func() (*di.Container, error) {
			buildContainerCalls++
			return di.New(), nil
		},
		buildProcess: func(context.Context, *di.Container, *di.RobotProcessConfig) (*di.RobotProcess, error) {
			t.Fatal("process builder must not run after source failure")
			return nil, nil
		},
		startMetrics: startMetricsServer,
	})
	require.ErrorIs(t, err, loadErr)
	require.Zero(t, buildContainerCalls, "loader failure precedes container, registrations, and producers")
}

func t63R14MainDB(t *testing.T) *sql.DB {
	t.Helper()
	u, err := url.Parse(testdb.URL(t))
	require.NoError(t, err)
	base := *u
	u.Path = "/postgres"
	admin, err := sql.Open("postgres", u.String())
	require.NoError(t, err)
	name := "t63_main_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	_, err = admin.Exec(`CREATE DATABASE "` + name + `"`)
	require.NoError(t, err)
	base.Path = "/" + name
	db, err := sql.Open("postgres", base.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
		_, err := admin.Exec(`DROP DATABASE "` + name + `" WITH (FORCE)`)
		require.NoError(t, err)
		require.NoError(t, admin.Close())
	})
	cmd := exec.Command("goose", "-dir", "../../migrations", "postgres", base.String(), "up-to", "20261002000001")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", strings.ReplaceAll(string(output), base.String(), "[test DSN]"))
	return db
}
func t63R14MainYAML(account, name string) string {
	return fmt.Sprintf("account_id: %q\nname: %q\nstrategy_type: FuturesUniversalClassic\nsymbol: TEST@TEST\nexchange: finam\nconfig:\n  version: 1\n  instrument_type: CNY\n  start_capital: 100\n", account, name)
}

type t63R14MainSource struct {
	files fstest.MapFS
	mode  string
}

func (s *t63R14MainSource) Stat(name string) (fs.FileInfo, error) {
	if name == "config" && (s.mode == "missing_dir" || s.mode == "denied_dir") {
		return nil, fmt.Errorf("injected %s", s.mode)
	}
	return fs.Stat(s.files, name)
}
func (s *t63R14MainSource) ReadDir(name string) ([]fs.DirEntry, error) {
	if s.mode == "enumeration" {
		return nil, fmt.Errorf("injected enumeration")
	}
	return fs.ReadDir(s.files, name)
}
func (s *t63R14MainSource) ReadFile(name string) ([]byte, error) {
	if s.mode == "unreadable" {
		return nil, fmt.Errorf("injected unreadable")
	}
	data, err := fs.ReadFile(s.files, name)
	if s.mode == "disappeared" {
		delete(s.files, name)
	}
	if s.mode == "changed" {
		changed := *s.files[name]
		changed.Data = append(append([]byte(nil), changed.Data...), byte(' '))
		s.files[name] = &changed
	}
	return data, err
}
func t63R14MainSourceFor(bodies []string) *t63R14MainSource {
	s := &t63R14MainSource{files: fstest.MapFS{"config": &fstest.MapFile{Mode: fs.ModeDir | 0700}}}
	for i, body := range bodies {
		s.files[fmt.Sprintf("config/%d.yaml", i)] = &fstest.MapFile{Data: []byte(body), Mode: 0600}
	}
	return s
}
func t63R14MainRefusal(t *testing.T, source *t63R14MainSource) error {
	t.Helper()
	db := t63R14MainDB(t)
	ctx := context.Background()
	rs := store.NewRobotStore(db)
	old, err := rs.CreateOrGetByName(ctx, "A", &store.Robot{Name: "old", StrategyType: "FuturesUniversalClassic", Symbol: "TEST@TEST", Exchange: "finam", Status: store.RobotStatusRunning})
	require.NoError(t, err)
	builds := 0
	_, _, _, err = prepareRobotProcess(ctx, &di.RobotProcessConfig{AccountID: "A", Glob: "config/*.yaml"}, processBootstrapDependencies{
		loadConfigs:    trading_robot.NewRobotConfigLoader(source).Load,
		buildContainer: func() (*di.Container, error) { builds++; return di.New(), nil },
		buildProcess: func(context.Context, *di.Container, *di.RobotProcessConfig) (*di.RobotProcess, error) {
			t.Fatal("ошибка source должна остановить bootstrap до registration/producers/supervisor")
			return nil, nil
		}, startMetrics: startMetricsServer})
	require.Error(t, err)
	require.Zero(t, builds)
	rows, readErr := rs.List(ctx, "A")
	require.NoError(t, readErr)
	require.Equal(t, []*store.Robot{old}, rows)
	var runs int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM robot_runs`).Scan(&runs))
	require.Zero(t, runs)
	return err
}
func TestT63R11MainBootstrap(t *testing.T) {
	t.Run("AC_OBS_004", t63R14StartupDiagnostics)
	t.Run("AC_ERR_004", t63R14PartialBootstrap)
	t.Run("AC_ERR_001", func(t *testing.T) {
		for _, mode := range []string{"missing_dir", "denied_dir", "enumeration", "unreadable", "disappeared", "changed"} {
			t.Run(mode, func(t *testing.T) {
				source := t63R14MainSourceFor([]string{t63R14MainYAML("A", "valid")})
				source.mode = mode
				t63R14MainRefusal(t, source)
			})
		}
	})
	t.Run("AC_ERR_002", func(t *testing.T) {
		valid := t63R14MainYAML("A", "one")
		for _, invalid := range []string{strings.ReplaceAll(t63R14MainYAML("A", "two"), "FuturesUniversalClassic", "unknown"), strings.ReplaceAll(t63R14MainYAML("A", "two"), "start_capital: 100", "start_capital: 0"), "invalid: [", strings.ReplaceAll(t63R14MainYAML("A", "two"), `account_id: "A"`, `account_id: 123`)} {
			for _, reverse := range []bool{false, true} {
				t.Run(fmt.Sprintf("case_%t", reverse), func(t *testing.T) {
					bodies := []string{valid, invalid}
					if reverse {
						bodies[0], bodies[1] = bodies[1], bodies[0]
					}
					t63R14MainRefusal(t, t63R14MainSourceFor(bodies))
				})
			}
		}
	})
	t.Run("AC_ERR_003", func(t *testing.T) {
		bodies := []string{t63R14MainYAML("A", "same"), strings.ReplaceAll(t63R14MainYAML("A", "same"), "start_capital: 100", "start_capital: 200"), t63R14MainYAML("A", "other")}
		for _, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
			t.Run(fmt.Sprint(order), func(t *testing.T) {
				err := t63R14MainRefusal(t, t63R14MainSourceFor([]string{bodies[order[0]], bodies[order[1]], bodies[order[2]]}))
				require.Contains(t, err.Error(), "conflicting robot config")
				require.Contains(t, err.Error(), `"A"/"same"`)
				require.Contains(t, err.Error(), "config/")
			})
		}
	})
	t.Run("AC_CONF_001", func(t *testing.T) {
		for _, body := range []string{strings.ReplaceAll(t63R14MainYAML("A", "one"), "account_id: \"A\"\n", ""), t63R14MainYAML("", "one"), "name: one\nstrategy_type: FuturesUniversalClassic\nsymbol: TEST@TEST\nconfig:\n  account_id: A\n  version: 1\n  instrument_type: CNY\n  start_capital: 100\n"} {
			t63R14MainRefusal(t, t63R14MainSourceFor([]string{body}))
		}
		for _, missing := range []bool{false, true} {
			t.Run(fmt.Sprint(missing), func(t *testing.T) {
				t.Setenv("FINAM_API_KEY", "offline-placeholder")
				t.Setenv("FINAM_ACCOUNT_ID", "")
				if missing {
					require.NoError(t, os.Unsetenv("FINAM_ACCOUNT_ID"))
				}
				calls := 0
				err := runWithBootstrap(processBootstrapDependencies{loadConfigs: func(string, string) (trading_robot.RobotConfigSet, error) {
					calls++
					return trading_robot.RobotConfigSet{}, nil
				}})
				require.ErrorContains(t, err, "FINAM_ACCOUNT_ID")
				require.Zero(t, calls)
			})
		}
	})
}

func t63R14PartialBootstrap(t *testing.T) {
	db := t63R14MainDB(t)
	ctx := context.Background()
	_, err := db.Exec(`CREATE FUNCTION t63_reject_second() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.name='second' THEN RAISE EXCEPTION 'injected second registration'; END IF; RETURN NEW; END $$; CREATE TRIGGER t63_reject_second BEFORE INSERT ON robots FOR EACH ROW EXECUTE FUNCTION t63_reject_second()`)
	require.NoError(t, err)
	source := t63R14MainSourceFor([]string{t63R14MainYAML("A", "first"), t63R14MainYAML("A", "second"), t63R14MainYAML("A", "third")})
	container := di.New()
	container.Register("robotService", trading_robot.NewRobotService("A", store.NewRobotStore(db)))
	bus := events.NewAsyncBus(ctx, zap.NewNop())
	process := &di.RobotProcess{AccountID: "A", Container: container, Logger: zap.NewNop(), AsyncBus: bus}
	t.Setenv("FINAM_ACCOUNT_ID", "A")
	t.Setenv("FINAM_API_KEY", "offline-test")
	t.Setenv("PROCESS_CONFIG", "")
	built := 0
	err = runWithBootstrap(processBootstrapDependencies{
		loadConfigs: func(_, account string) (trading_robot.RobotConfigSet, error) {
			return trading_robot.NewRobotConfigLoader(source).Load("config/*.yaml", account)
		},
		buildContainer: func() (*di.Container, error) { return container, nil },
		buildProcess: func(context.Context, *di.Container, *di.RobotProcessConfig) (*di.RobotProcess, error) {
			built++
			return process, nil
		},
		startMetrics: func(*zap.Logger, *monitoring.Metrics, *monitoring.HealthRegistry, string) (*http.ServeMux, error) {
			t.Fatal("metrics/supervisor не должны стартовать после seed failure")
			return nil, nil
		},
	})
	require.ErrorContains(t, err, "injected second registration")
	require.Equal(t, 1, built)
	rows, err := store.NewRobotStore(db).List(ctx, "A")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "first", rows[0].Name)
	var runs int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM robot_runs`).Scan(&runs))
	require.Zero(t, runs)
	require.ErrorContains(t, bus.RegisterRobot("after-close", "after-close", func(context.Context, *events.StrategySignal) error { return nil }), "closed")
	// Closed process не разрешает отложенный старт producers.
	require.Error(t, process.Start(ctx))
}

func t63R14StartupDiagnostics(t *testing.T) {
	t.Setenv("FINAM_ACCOUNT_ID", "A")
	t.Setenv("FINAM_API_KEY", "offline-test")
	t.Setenv("PROCESS_CONFIG", "")
	for _, reason := range []string{"source_error", "validation_error"} {
		t.Run(reason, func(t *testing.T) {
			source := t63R14MainSourceFor([]string{t63R14MainYAML("A", "local-name")})
			if reason == "source_error" {
				source.mode = "unreadable"
			} else {
				source.files["config/0.yaml"].Data = []byte(strings.ReplaceAll(t63R14MainYAML("A", "local-name"), "FuturesUniversalClassic", "unsupported"))
			}
			var output bytes.Buffer
			logger := zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&output), zapcore.DebugLevel))
			builds := 0
			err := runWithBootstrap(processBootstrapDependencies{
				newStartupLogger: func(*di.RobotProcessConfig) (*zap.Logger, error) { return logger, nil },
				loadConfigs: func(_, account string) (trading_robot.RobotConfigSet, error) {
					return trading_robot.NewRobotConfigLoader(source).Load("config/*.yaml", account)
				},
				buildContainer: func() (*di.Container, error) { builds++; return di.New(), nil },
				buildProcess: func(context.Context, *di.Container, *di.RobotProcessConfig) (*di.RobotProcess, error) {
					t.Fatal("source/validation refusal precedes process")
					return nil, nil
				},
				startMetrics: func(*zap.Logger, *monitoring.Metrics, *monitoring.HealthRegistry, string) (*http.ServeMux, error) {
					t.Fatal("startup refusal precedes producers/supervisor")
					return nil, nil
				},
			})
			require.Error(t, err)
			require.Zero(t, builds)
			var entry map[string]any
			require.NoError(t, json.Unmarshal(bytes.TrimSpace(output.Bytes()), &entry))
			require.Equal(t, "error", entry["level"])
			require.Equal(t, reason, entry["reason"])
			require.Equal(t, "A", entry["account"])
			require.Equal(t, "config/0.yaml", entry["source"])
			if reason == "validation_error" {
				require.Equal(t, "local-name", entry["name"])
			}
			require.NotContains(t, output.String(), "offline-test")
			require.NotContains(t, output.String(), "start_capital")
		})
	}
}
