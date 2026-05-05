# Belize Holidays API

A Go-based REST API for Belize public and bank holidays with a beautiful web interface.

## Project Structure

```
belize-holidays-api/
├── main.go                 # Application entry point
├── go.mod                  # Go module dependencies
├── index.html             # Web interface
├── styles.css             # CSS styles
├── script.js              # JavaScript functionality
├── models/
│   └── models.go          # Data structures and types
├── database/
│   ├── database.go        # Database connection and operations
│   └── schema.sql         # Database schema
├── handlers/
│   └── handlers.go        # HTTP request handlers
├── routes/
│   └── routes.go          # Route definitions
├── utils/
│   └── utils.go           # Helper functions
└── errors/
    └── errors.go          # Error handling
```

## Features

- **REST API Endpoints**:
  - `/api/holidays/today-check` - Check if today is a holiday
  - `/api/holidays/next` - Get the next upcoming holiday
  - `/api/holidays/this-month` - Holidays in current month
  - `/api/holidays/next-month` - Holidays in next month
  - `/api/holidays/year/{year}` - All holidays for a specific year
  - `/api/holidays/occasions` - All occasion names
  - `/api/holidays/dates` - All holiday dates
  - `/api/holidays/days` - All weekdays of holidays

- **Web Interface**: Beautiful, responsive UI built with HTML, CSS, and JavaScript
- **PostgreSQL Database**: Persistent storage for holiday data
- **Modular Architecture**: Clean separation of concerns

## Setup

### Prerequisites

- Go 1.22+
- PostgreSQL database

### Database Setup

1. Create a PostgreSQL database:
```sql
CREATE DATABASE belize_holidays;
```

2. Run the schema:
```bash
psql -d belize_holidays -f database/schema.sql
```

### Environment Variables

Create a `.env` file in the root directory with the following variables:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_username
DB_PASSWORD=your_password
DB_NAME=belize_holidays
DB_SSLMODE=disable
PORT=3000
SEED_DB=false
```

Alternatively, you can set these as environment variables in your system or terminal session.

### Running the Application

1. Install dependencies:
```bash
go mod tidy
```

2. Seed the database with holiday data:
```bash
SEED_DB=true go run main.go
```

3. Start the server:
```bash
go run main.go
```

The API will be available at `http://localhost:3000`

## API Usage

### Check if today is a holiday
```bash
curl http://localhost:3000/api/holidays/today-check
```

### Get next holiday
```bash
curl http://localhost:3000/api/holidays/next
```

### Get holidays for a specific year
```bash
curl http://localhost:3000/api/holidays/year/2026
```

## Development

The project is organized into separate packages for maintainability:

- `models`: Data structures and business logic
- `database`: Database operations and connections
- `handlers`: HTTP request handling
- `routes`: Route configuration
- `utils`: Utility functions
- `errors`: Error handling and responses

## License

Built with ❤️ for Belize