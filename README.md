<div align="center">

# Project1

### *A powerful Go-based REST API built with modern architecture*

![Go Version](https://img.shields.io/badge/Go-1.25.4-00ADD8?style=for-the-badge&logo=go)
![Chi Router](https://img.shields.io/badge/Chi-v5.2.3-00C7B7?style=for-the-badge)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-pgx--v5-316192?style=for-the-badge&logo=postgresql)

</div>

---

## Features

- **Clean Architecture** - Separated concerns with adapters and internal modules
- **High Performance** - Built with Chi router for blazing-fast routing
- **PostgreSQL Integration** - Using pgx/v5 for robust database operations
- **Environment Config** - Secure configuration management with godotenv
- **Scalable Structure** - Modular design for easy expansion

## Tech Stack

- **Language:** Go 1.25.4
- **Router:** Chi v5
- **Database:** PostgreSQL (pgx/v5)
- **Config:** godotenv

## Prerequisites

Before you begin, ensure you have the following installed:

- [Go 1.25.4+](https://golang.org/dl/)
- [PostgreSQL](https://www.postgresql.org/download/)
- Git

## Quick Start

### 1. Clone the Repository

```bash
git clone https://github.com/CODECZERO/project1.git
cd project1
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Set Up Environment

Create a `.env` file in the root directory:

```env
DATABASE_URL=your_postgres_connection_string
PORT=8080
```

### 4. Run the Application

```bash
# Development mode
go run cmd/main.go

# Or run the API directly
go run cmd/api.go
```

### 5. Build for Production

```bash
go build -o bin/project1 cmd/main.go
./bin/project1
```

## Project Structure

```
project1/
├── cmd/
│   ├── main.go          # Application entry point
│   └── api.go           # API server setup
├── internal/
│   ├── adapters/        # External integrations
│   ├── env/             # Environment configuration
│   ├── json/            # JSON utilities
│   └── product/         # Product domain logic
├── .env                 # Environment variables
├── go.mod               # Go module definition
├── go.sum               # Dependency checksums
├── sqlc.yaml            # SQL compiler config
└── README.md            # You are here!
```

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

## Development

```bash
# Format code
go fmt ./...

# Lint code (requires golangci-lint)
golangci-lint run

# Generate SQLC code
sqlc generate
```

## Building

```bash
# Build for current platform
go build -o bin/project1 cmd/main.go

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o bin/project1-linux cmd/main.go

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o bin/project1.exe cmd/main.go
```

## Contributing

Contributions are what make the open-source community amazing! Any contributions you make are **greatly appreciated**.

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## License

Distributed under the MIT License. See `LICENSE` for more information.

## Contact

**CODECZERO** - [@CODECZERO](https://github.com/CODECZERO)

Project Link: [https://github.com/CODECZERO/project1](https://github.com/CODECZERO/project1)

---

<div align="center">

### Star this repo if you find it helpful!

Made with by CODECZERO

</div>
