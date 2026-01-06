package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"helix/internal/domain"
	"helix/internal/engine"
)

type Server struct {
	Engine    *engine.Engine
	Port      int
	Conflicts []engine.Conflict
}

func New(e *engine.Engine, port int, conflicts []engine.Conflict) *Server {
	return &Server{
		Engine:    e,
		Port:      port,
		Conflicts: conflicts,
	}
}

func (s *Server) Start() error {
	http.HandleFunc("/api/conflicts", s.handleConflicts)
	http.HandleFunc("/api/resolve", s.handleResolve)
	
	// Serve static files from embedded FS or local directory (dev mode)
	fs := http.FileServer(http.Dir("./web/dist"))
	http.Handle("/", fs)

	fmt.Printf("Server starting on http://localhost:%d\n", s.Port)
	return http.ListenAndServe(fmt.Sprintf(":%d", s.Port), nil)
}

func (s *Server) handleConflicts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.Conflicts)
}

func (s *Server) handleResolve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		FilePath string                    `json:"file_path"`
		Variable string                    `json:"variable"`
		Strategy domain.ResolutionStrategy `json:"strategy"`
		Reason   string                    `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res := domain.Resolution{
		Strategy: req.Strategy,
		Reason:   req.Reason,
	}

	s.Engine.Memory.SetResolution(req.FilePath, req.Variable, res)
	if err := s.Engine.Memory.Save(); err != nil {
		http.Error(w, "Failed to save resolution", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
