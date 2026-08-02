package api

import (
	"net/http"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	trading "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
)

type Server struct {
	router         *http.ServeMux
	executionStore store.ExecutionStoreInterface
	labelStore     *store.ExecutionLabelStore
	reportStore    *store.ReportStore
	dealStore      *store.DealStore
	factory        *trading.Factory
}

func NewServer(execStore store.ExecutionStoreInterface, labelStore *store.ExecutionLabelStore, reportStore *store.ReportStore, dealStore *store.DealStore, factory *trading.Factory) *Server {
	s := &Server{
		router:         http.NewServeMux(),
		executionStore: execStore,
		labelStore:     labelStore,
		reportStore:    reportStore,
		dealStore:      dealStore,
		factory:        factory,
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.router.HandleFunc("GET /api/v1/health", cors(handleHealth))
	s.router.HandleFunc("GET /api/v1/executions", cors(s.handleGetExecutions))
	s.router.HandleFunc("DELETE /api/v1/executions", cors(s.handleDeleteExecutions))
	s.router.HandleFunc("GET /api/v1/available-trading-systems", cors(s.handleGetAvailableTradingSystems))
	s.router.HandleFunc("GET /api/v1/reports", cors(s.handleGetReports))
	s.router.HandleFunc("GET /api/v1/reports/general", cors(s.handleGetGeneralReports))
	s.router.HandleFunc("GET /api/v2/reports/general", cors(s.handleGetGeneralReportsV2))
	s.router.HandleFunc("GET /api/v1/metric-distribution", cors(s.handleGetMetricDistribution))
	s.router.HandleFunc("GET /api/v1/deals", cors(s.handleGetDeals))
	s.router.HandleFunc("GET /api/v1/execution_labels", cors(s.handleGetExecutionLabels))
	s.router.HandleFunc("GET /api/v1/label_values", cors(s.handleGetLabelValues))
	s.router.HandleFunc("GET /api/v1/scenario-filters", cors(s.handleGetScenarioFilters))
}

func cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Access-Control-Max-Age", "3600")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.router.ServeHTTP(w, r)
}
