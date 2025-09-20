# Go Local Server

A simple HTTP server built with Go that provides basic REST API endpoints and a web interface.

## Features

- 🚀 Simple HTTP server on port 8080
- 📊 Health check endpoint
- 🌐 Web interface with endpoint documentation
- 🔌 REST API endpoints
- ⏰ Time-based responses
- 📝 JSON responses

## Quick Start

1. **Run the server:**
   ```bash
   go run main.go
   ```

2. **Open your browser:**
   Navigate to `http://localhost:8080`

## Available Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | Home page with server information |
| GET | `/health` | Health check with uptime |
| GET | `/api/hello` | Hello message API |
| GET | `/api/time` | Current server time API |

## Example API Responses

### Health Check (`/health`)
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z",
  "uptime": "2m30s"
}
```

### Hello API (`/api/hello`)
```json
{
  "message": "Hello from Go server!",
  "time": "2024-01-15T10:30:00Z",
  "status": "success"
}
```

### Time API (`/api/time`)
```json
{
  "message": "Current server time",
  "time": "2024-01-15T10:30:00Z",
  "status": "success"
}
```

## Development

### Prerequisites
- Go 1.21 or later

### Running the Server
```bash
# Run directly
go run main.go

# Or build and run
go build -o server main.go
./server
```

### Stopping the Server
Press `Ctrl+C` in the terminal to stop the server.

## Project Structure

```
.
├── main.go      # Main server code
├── go.mod       # Go module file
└── README.md    # This file
```

## Customization

You can easily extend this server by:

1. **Adding new routes** in the `main()` function
2. **Creating new handlers** following the existing pattern
3. **Modifying the port** by changing the `port` variable
4. **Adding middleware** for logging, authentication, etc.

## Example: Adding a New Endpoint

```go
// Add this to main() function
http.HandleFunc("/api/users", usersHandler)

// Add this handler function
func usersHandler(w http.ResponseWriter, r *http.Request) {
    users := []string{"Alice", "Bob", "Charlie"}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(users)
}
```

Enjoy your local Go server! 🎉
