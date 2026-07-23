package handler

import (
	"encoding/json"
	"net/http"

	"github.com/vvargas2013/itinero/internal/model"
	"github.com/vvargas2013/itinero/internal/service"
)

type SearchHandler struct {
	searchService *service.SearchService
}

func NewSearchHandler(searchService *service.SearchService) *SearchHandler {
	return &SearchHandler{
		searchService: searchService,
	}
}

func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Origin == "" || len(req.Destinations) == 0 {
		http.Error(w, "Origin and destinations are required", http.StatusBadRequest)
		return
	}

	if req.PreferenceType == "" {
		req.PreferenceType = "cheapest"
	}

	if req.CabinClass == "" {
		req.CabinClass = "economy"
	}

	result, err := h.searchService.Search(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
