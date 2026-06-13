package main

import (
	"context"
	"flag"
	"log"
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
	scenarioConfig := flag.String("config", "config/scenario/div_farming_allocation_to_keep_period.yaml", "Путь к конфигу сценария")
	flag.Parse()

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
	executor.SetEnablePriceCache(config.EnablePriceCache)
	executor.SetPriceCacheWorkers(config.PriceCacheWorkers)

	if err := executor.Execute(ctx, config); err != nil {
		log.Fatalf("Ошибка выполнения сценария: %v", err)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Println("Завершение работы")
}
