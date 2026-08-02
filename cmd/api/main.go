package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/victor-diditskiy/finam-downloader/internal/api"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	tsFactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
)

func main() {
	addr := ":8081"

	// Создание контейнера зависимостей
	c, err := di.BuildContainer()
	if err != nil {
		log.Fatalf("Ошибка создания контейнера: %v", err)
	}
	defer c.DB().Close()

	// Получение зависимостей из контейнера
	execStore := c.MustResolve("executionStore").(store.ExecutionStoreInterface)
	labelStore := c.MustResolve("labelStore").(*store.ExecutionLabelStore)
	reportStore := c.MustResolve("reportStore").(*store.ReportStore)
	dealStore := c.MustResolve("dealStore").(*store.DealStore)
	factory := c.MustResolve("tsFactory").(*tsFactory.Factory)

	server := api.NewServer(execStore, labelStore, reportStore, dealStore, factory)

	fmt.Printf("Starting API server on %s\n", addr)
	fmt.Printf("Health endpoint: http://%s/api/v1/health\n", addr)
	fmt.Printf("Executions endpoint: http://%s/api/v1/executions\n", addr)
	fmt.Printf("Available trading systems: http://%s/api/v1/available-trading-systems\n", addr)

	if err := http.ListenAndServe(addr, server); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
