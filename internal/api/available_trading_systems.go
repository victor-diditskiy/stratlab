package api

import (
	"encoding/json"
	"net/http"
)

type GetAvailableTradingSystemsRequest struct{}

type GetAvailableTradingSystemsResponse struct {
	TradingSystems []string `json:"trading_systems"`
}

// Get available trading systems
// @Summary Получить доступные торговые системы
// @Description Возвращает список доступных торговых систем
// @Tags trading-systems
// @Accept json
// @Produce json
// @Success 200 {object} GetAvailableTradingSystemsResponse
// @Router /api/v1/available-trading-systems [get]
func (s *Server) handleGetAvailableTradingSystems(w http.ResponseWriter, r *http.Request) {
	var req GetAvailableTradingSystemsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && r.Body != http.NoBody {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if s.factory == nil {
		http.Error(w, "factory not initialized", http.StatusServiceUnavailable)
		return
	}

	availableSystems := s.factory.GetAvailableSystems()
	systems := make([]string, 0, len(availableSystems))
	for _, name := range availableSystems {
		systems = append(systems, string(name))
	}

	resp := GetAvailableTradingSystemsResponse{
		TradingSystems: systems,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
