package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
)

// DeleteExecutionsRequest defines request for deleting executions
type DeleteExecutionsRequest struct {
	IDs []string `json:"ids"`
}

// DeleteExecutionsResponse defines response for deleting executions
type DeleteExecutionsResponse struct {
	DeletedCount int `json:"deleted_count"`
}

// handleDeleteExecutions deletes executions by IDs
// @Summary Удалить прогоны
// @Description Удаляет прогоны по списку ID
// @Tags executions
// @Accept json
// @Produce json
// @Param body body DeleteExecutionsRequest true "Список ID прогонов"
// @Success 200 {object} DeleteExecutionsResponse
// @Error 400 {object} string "invalid request"
// @Error 500 {object} string "internal server error"
// @Router /api/v1/executions [delete]
func (s *Server) handleDeleteExecutions(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Parse request body
	var req DeleteExecutionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if err == io.EOF {
			http.Error(w, "request body is empty", http.StatusBadRequest)
			return
		}
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.IDs) == 0 {
		http.Error(w, "ids array is required and must not be empty", http.StatusBadRequest)
		return
	}

	// Delete executions
	deletedCount, err := s.executionStore.DeleteBatch(ctx, req.IDs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := DeleteExecutionsResponse{
		DeletedCount: deletedCount,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}