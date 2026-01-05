package api

import (
	"encoding/json"
	"net/http"

	"github.com/aggout/sudoku-solver/models"
	"github.com/aggout/sudoku-solver/sudoku"
)

// Handler handles HTTP requests for the Sudoku API
type Handler struct {
	solver *sudoku.Solver
}

// NewHandler creates a new API handler
func NewHandler(solver *sudoku.Solver) *Handler {
	return &Handler{solver: solver}
}

// SolveHandler handles POST /api/sudoku/solve requests
func (h *Handler) SolveHandler(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var req models.SudokuRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Solve the puzzle with step recording
	solution, steps, err := h.solver.Solve(req.Grid, true)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Build response
	solved := solution != nil
	response := models.SudokuResponse{
		Solution: solution,
		Solved:   solved,
		Steps:    steps,
	}

	// Send JSON response
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// CORSMiddleware handles CORS preflight requests
func CORSMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}
