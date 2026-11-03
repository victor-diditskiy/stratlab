package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/scenario"
)

// projectRoot возвращает корневую директорию проекта
func projectRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		log.Printf("projectRoot: os.Getwd error: %v, using \".\"", err)
		return "."
	}
	log.Printf("projectRoot: start from %s", dir)

	for {
		if _, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil {
			log.Printf("projectRoot: found go.mod at %s", dir)
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			log.Printf("projectRoot: go.mod not found, using %s", dir)
			return dir
		}
		dir = parent
	}
}

func main() {
	//scenarioConfig := flag.String("config", "config/scenario/div_farming_01.23_06.26.yaml", "Путь к конфигу сценария")
	//scenarioConfig := flag.String("config", "config/scenario/div_farming_div_size.yaml", "Путь к конфигу сценария")
	//scenarioConfig := flag.String("config", "config/scenario/futures_universal_classic_cny.yaml", "Путь к конфигу сценария")
	//scenarioConfig := flag.String("config", "config/scenario/futures_universal_classic_cny_batches_22_25_and_25+.yaml", "Путь к конфигу сценария")
	// scenarioConfig := flag.String("config", "config/scenario/trend_check_cny.yaml", "Путь к конфигу сценария")
	//scenarioConfig := flag.String("config", "config/scenario/filtered_trend_v1_with_skipping.yaml", "Путь к конфигу сценария")
	scenarioConfig := flag.String("config", "config/scenario/futures_universal_classic_many_instruments.yaml", "Путь к конфигу сценария")
	pprofPort := flag.String("pprof", "localhost:6060", "PPROF HTTP server address")
	flag.Parse()

	// Запуск pprof сервера
	go func() {
		log.Printf("PPROF server starting at http://%s/debug/pprof/", *pprofPort)
		if err := http.ListenAndServe(*pprofPort, nil); err != nil && err != http.ErrServerClosed {
			log.Printf("PPROF server error: %v", err)
		}
	}()

	ctx := context.Background()

	root := projectRoot()
	log.Printf("Корневая директория проекта: %s", root)

	// Создаём DI контейнер
	container, err := di.BuildContainer()
	if err != nil {
		log.Fatalf("Ошибка создания DI контейнера: %v", err)
	}

	configPath := *scenarioConfig
	if !filepath.IsAbs(configPath) {
		configPath = filepath.Join(root, configPath)
	}
	log.Printf("Загрузка конфига сценария: %s", configPath)
	config, err := scenario.Load(configPath)
	if err != nil {
		log.Fatalf("Ошибка загрузки конфига сценария: %v", err)
	}

	log.Printf("Сценарий: %s", config.Description)

	// Создаём и выполняем executor сценария
	executor := scenario.NewExecutorWithTSExecutor(
		container.SecuritiesStore(),
		container.DividendStore(),
		container.PriceCandleStore(),
		container.TSExecutor(),
		container.TSFactory(),
	)
	executor.SetPriceCacheWorkers(config.PriceCacheWorkers)

	if err := executor.Execute(ctx, config); err != nil {
		log.Fatalf("Ошибка выполнения сценария: %v", err)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Println("Завершение работы")
}
