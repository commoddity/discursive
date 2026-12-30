package usageui

import (
	"encoding/json"
	"net/http"

	"github.com/commoddity/discursive/internal/config"
)

// OURoutingDTO is the GET/PUT shape for /api/openuncensored-routing.
type OURoutingDTO struct {
	Strategy string `json:"strategy"`
}

func (s *Server) handleOpenUncensoredRouting(w http.ResponseWriter, r *http.Request) {
	if s.live == nil {
		http.Error(w, "settings not available", http.StatusServiceUnavailable)
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.writeOpenUncensoredRouting(w)
	case http.MethodPut, http.MethodPost:
		s.saveOpenUncensoredRouting(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) writeOpenUncensoredRouting(w http.ResponseWriter) {
	writeJSON(w, OURoutingDTO{Strategy: s.live.OpenUncensoredRouting().Strategy})
}

func (s *Server) saveOpenUncensoredRouting(w http.ResponseWriter, r *http.Request) {
	var dto OURoutingDTO
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&dto); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if err := s.live.SetOpenUncensoredRouting(config.OpenUncensoredRouting{Strategy: dto.Strategy}); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.writeOpenUncensoredRouting(w)
}
