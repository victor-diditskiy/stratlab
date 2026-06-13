package api

import (
	"context"
	"encoding/json"
	"net/http"
)

// GetLabelValuesResponse defines response for getting label values
type GetLabelValuesResponse struct {
	Labels []LabelValuesItem `json:"labels"`
}

// LabelValuesItem represents label with its values
type LabelValuesItem struct {
	Label  string   `json:"label"`
	Values []string `json:"values"`
}

// handleGetLabelValues returns all label values
func (s *Server) handleGetLabelValues(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Get all labels
	labels, err := s.labelStore.GetAll(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := GetLabelValuesResponse{
		Labels: make([]LabelValuesItem, 0, len(labels)),
	}

	// For each label, get all its values
	for _, label := range labels {
		values, err := s.labelStore.GetLabelValuesByLabelID(ctx, label.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		valueStrings := make([]string, 0, len(values))
		for _, v := range values {
			valueStrings = append(valueStrings, v.Value)
		}

		resp.Labels = append(resp.Labels, LabelValuesItem{
			Label:  label.Name,
			Values: valueStrings,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}