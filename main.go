package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/aggout/sudoku-solver/api"
	"github.com/aggout/sudoku-solver/sudoku"
)

func main() {
	// Create solver
	solver := sudoku.NewSolver()

	// Create API handler
	handler := api.NewHandler(solver)

	// Set up routes
	http.HandleFunc("/api/sudoku/solve", api.CORSMiddleware(handler.SolveHandler))

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK")
	})

	// Start server
	port := "8080"
	fmt.Printf("🚀 Sudoku Solver API running on http://localhost:%s\n", port)
	fmt.Printf("📝 POST /api/sudoku/solve - Solve a Sudoku puzzle\n")
	fmt.Printf("❤️  GET  /health - Health check\n")

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
