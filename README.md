# Sudoku Solver - Go Implementation

A generic backtracking algorithm implementation in Go, demonstrated with a Sudoku solver and HTTP API.

## Architecture

This project implements a **generic backtracking framework** that can solve any constraint satisfaction problem. The implementation is type-safe using Go generics.

### Components

- **`backtracking/`** - Generic backtracking framework
  - `Problem[State, Position, Value]` - Interface for any backtracking problem
  - `Solver[State, Position, Value]` - Generic solver implementing the backtracking algorithm

- **`sudoku/`** - Sudoku-specific implementation
  - `Problem` - Implements the backtracking problem interface for Sudoku
  - `Solver` - High-level Sudoku solver service

- **`models/`** - Data models for API requests/responses
- **`api/`** - HTTP API handlers
- **`main.go`** - HTTP server entry point

## Features

- ✨ Generic backtracking framework reusable for N-Queens, graph coloring, etc.
- 🧩 Sudoku solver with constraint validation
- 📊 Step-by-step recording of the solving process
- 🌐 RESTful HTTP API
- 🔒 CORS support for frontend integration

## Getting Started

### Prerequisites

- Go 1.18+ (for generics support)

### Installation

```bash
# Clone or navigate to the project
cd ~/development/go/sudoku-solver

# Download dependencies (if any are added later)
go mod download

# Run the application
go run main.go
```

### Running the Server

```bash
go run main.go
```

The server will start on `http://localhost:8080`

### Building

```bash
# Build the binary
go build -o sudoku-solver

# Run the binary
./sudoku-solver
```

## API Usage

### Solve a Sudoku Puzzle

**Endpoint:** `POST /api/sudoku/solve`

**Request:**
```json
{
  "grid": [
    [5,3,0,0,7,0,0,0,0],
    [6,0,0,1,9,5,0,0,0],
    [0,9,8,0,0,0,0,6,0],
    [8,0,0,0,6,0,0,0,3],
    [4,0,0,8,0,3,0,0,1],
    [7,0,0,0,2,0,0,0,6],
    [0,6,0,0,0,0,2,8,0],
    [0,0,0,4,1,9,0,0,5],
    [0,0,0,0,8,0,0,7,9]
  ]
}
```

**Response:**
```json
{
  "solution": [[5,3,4,6,7,8,9,1,2], ...],
  "solved": true,
  "steps": [
    {"row": 0, "col": 2, "value": 4, "type": "PLACE"},
    {"row": 0, "col": 3, "value": 6, "type": "PLACE"},
    ...
  ]
}
```

### Health Check

**Endpoint:** `GET /health`

**Response:** `OK`

## Example with curl

```bash
curl -X POST http://localhost:8080/api/sudoku/solve \
  -H "Content-Type: application/json" \
  -d '{
    "grid": [
      [5,3,0,0,7,0,0,0,0],
      [6,0,0,1,9,5,0,0,0],
      [0,9,8,0,0,0,0,6,0],
      [8,0,0,0,6,0,0,0,3],
      [4,0,0,8,0,3,0,0,1],
      [7,0,0,0,2,0,0,0,6],
      [0,6,0,0,0,0,2,8,0],
      [0,0,0,4,1,9,0,0,5],
      [0,0,0,0,8,0,0,7,9]
    ]
  }'
```

## Extending the Framework

The generic backtracking framework can be used to solve other problems. Here's how to implement the N-Queens problem:

```go
type NQueensProblem struct {
    n int
}

func (p *NQueensProblem) IsComplete(state [][]bool) bool {
    // Check if all rows have a queen
}

func (p *NQueensProblem) FindNextPosition(state [][]bool) (int, bool) {
    // Return next empty row
}

func (p *NQueensProblem) GetCandidates(state [][]bool, row int) []int {
    // Return all columns to try
}

func (p *NQueensProblem) IsValid(state [][]bool, row int, col int) bool {
    // Check no queens in same column or diagonals
}

// ... implement Place, Unplace, RecordPlace, RecordBacktrack
```

## Project Structure

```
sudoku-solver/
├── main.go                 # HTTP server entry point
├── go.mod                  # Go module file
├── README.md              # This file
├── backtracking/          # Generic backtracking framework
│   ├── problem.go         # Problem interface
│   └── solver.go          # Generic solver
├── sudoku/                # Sudoku implementation
│   ├── problem.go         # Sudoku problem
│   └── solver.go          # Sudoku solver
├── models/                # Data models
│   └── models.go          # Request/response models
└── api/                   # HTTP API
    └── handlers.go        # HTTP handlers
```

## License

This is a demonstration project for educational purposes.
