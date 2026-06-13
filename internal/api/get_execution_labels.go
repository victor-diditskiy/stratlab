package api

import (
	"context"
	"encoding/json"
	"net/http"
)

// GetExecutionLabelsResponse defines response for getting execution labels
type GetExecutionLabelsResponse struct {
	Labels []ExecutionLabelItem `json:"labels"`
}

// ExecutionLabelItem represents a single label in the response
type ExecutionLabelItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

// handleGetExecutionLabels returns all execution labels
// @Summary Получить все метки прогонов
// @Description Возвращает список всех меток из таблицы execution_labels
// @Tags execution-labels
// @Accept json
// @Produce json
// @Success 200 {object} GetExecutionLabelsResponse
// @Router /api/v1/execution_labels [get]
func (s *Server) handleGetExecutionLabels(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	labels, err := s.labelStore.GetAll(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := GetExecutionLabelsResponse{
		Labels: make([]ExecutionLabelItem, 0, len(labels)),
	}

	for _, label := range labels {
		resp.Labels = append(resp.Labels, ExecutionLabelItem{
			ID:        label.ID,
			Name:      label.Name,
			CreatedAt: label.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}