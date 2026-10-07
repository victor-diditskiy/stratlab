package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// GetDealsRequest defines request parameters for getting deals
type GetDealsRequest struct {
	ExecutionID string `json:"execution_id"`
	Limit       int    `json:"limit"`
}

// GetDealsResponse defines response for getting deals
type GetDealsResponse struct {
	Deals []DealItem `json:"deals"`
}

// DealItem represents a single deal in the response
type DealItem struct {
	ID            string  `json:"id"`
	ExecutionID   string  `json:"execution_id"`
	ReportOrdinal *int    `json:"report_ordinal"`
	Ticker        string  `json:"ticker"`
	DealType      string  `json:"deal_type"`
	InDate        string  `json:"in_date"`
	InPrice       float64 `json:"in_price"`
	OutDate       string  `json:"out_date"`
	OutPrice      float64 `json:"out_price"`
	Size          int64   `json:"size"`
	Commission    float64 `json:"commission"`
	Profit        float64 `json:"profit"`
	ProfitRel     float64 `json:"profit_rel"`
	MFE           float64 `json:"mfe"`
	MFERel        float64 `json:"mfe_rel"`
	MAE           float64 `json:"mae"`
	MAERel        float64 `json:"mae_rel"`
	Slippage      float64 `json:"slippage"`
}

func dealItemFromStore(d *store.Deal) DealItem {
	return DealItem{
		ID: d.ID, ExecutionID: d.ExecutionID, ReportOrdinal: d.ReportOrdinal,
		Ticker: d.Ticker, DealType: d.Type.String(),
		InDate: d.InDate.UTC().Format("2006-01-02T15:04:05Z"), InPrice: d.InPrice,
		OutDate: d.OutDate.UTC().Format("2006-01-02T15:04:05Z"), OutPrice: d.OutPrice,
		Size: d.Size, Commission: d.Commission, Profit: d.Profit, ProfitRel: d.ProfitRel,
		MFE: d.MFE, MFERel: d.MFERel, MAE: d.MAE, MAERel: d.MAERel, Slippage: d.Slippage,
	}
}

// handleGetDeals returns filtered deals
func (s *Server) handleGetDeals(w http.ResponseWriter, r *http.Request) {
	filter := store.DealFilter{}

	if executionID := r.URL.Query().Get("execution_id"); executionID != "" {
		filter.ExecutionID = executionID
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			filter.Limit = l
		}
	}

	deals, err := s.dealStore.FindBy(r.Context(), filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := GetDealsResponse{
		Deals: make([]DealItem, 0, len(deals)),
	}

	for _, d := range deals {
		resp.Deals = append(resp.Deals, dealItemFromStore(d))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
