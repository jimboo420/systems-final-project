package database

import (
	"belize-holidays-api/models"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var DB *sql.DB

// createDatabaseIfNotExists creates the database if it doesn't exist
func createDatabaseIfNotExists(host, port, user, password, dbname, sslmode string) error {
	// Connect to default 'postgres' database first
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=%s",
		host, port, user, password, sslmode)

	tempDB, err := sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to connect to postgres database: %w", err)
	}
	defer tempDB.Close()

	if err = tempDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping postgres database: %w", err)
	}

	// Check if database exists
	var exists bool
	err = tempDB.QueryRow("SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", dbname).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check if database exists: %w", err)
	}

	if !exists {
		// Create the database
		_, err = tempDB.Exec(fmt.Sprintf("CREATE DATABASE %s", dbname))
		if err != nil {
			return fmt.Errorf("failed to create database: %w", err)
		}
		log.Printf("Created database: %s", dbname)
	}

	return nil
}

// createHolidaysTable creates the holidays table if it doesn't exist
func createHolidaysTable() error {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS holidays (
		id SERIAL PRIMARY KEY,
		day VARCHAR(20) NOT NULL,
		date VARCHAR(30) NOT NULL,
		month INTEGER NOT NULL CHECK (month BETWEEN 1 AND 12),
		day_of_month INTEGER NOT NULL CHECK (day_of_month BETWEEN 1 AND 31),
		year INTEGER NOT NULL,
		occasion VARCHAR(100) NOT NULL,
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW(),
		UNIQUE(year, month, day_of_month)
	);`

	_, err := DB.Exec(createTableSQL)
	if err != nil {
		return fmt.Errorf("failed to create holidays table: %w", err)
	}

	log.Println("Holidays table is ready")
	return nil
}

// InitDB initializes the PostgreSQL database connection
func InitDB() error {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("failed to load .env file: %w", err)
	}

	host := getRequiredEnv("DB_HOST")
	port := getRequiredEnv("DB_PORT")
	user := getRequiredEnv("DB_USER")
	password := getRequiredEnv("DB_PASSWORD")
	dbname := getRequiredEnv("DB_NAME")
	sslmode := getRequiredEnv("DB_SSLMODE")

	// Create database if it doesn't exist
	if err := createDatabaseIfNotExists(host, port, user, password, dbname, sslmode); err != nil {
		return err
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to open database connection: %w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// Create holidays table if it doesn't exist
	if err := createHolidaysTable(); err != nil {
		return err
	}

	log.Println("Connected to PostgreSQL database")
	return nil
}

// CloseDB closes the database connection
func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// getRequiredEnv gets a required environment variable or returns an error
func getRequiredEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("Error: Required environment variable %s is not set", key)
	}
	return value
}

// GetHolidaysByMonth retrieves holidays for a specific year and month
func GetHolidaysByMonth(year, month int) ([]models.Holiday, error) {
	query := `
		SELECT id, day, date, month, day_of_month, year, occasion, created_at, updated_at
		FROM holidays
		WHERE year = $1 AND month = $2
		ORDER BY day_of_month`

	rows, err := DB.Query(query, year, month)
	if err != nil {
		return nil, fmt.Errorf("failed to query holidays by month: %w", err)
	}
	defer rows.Close()

	var holidays []models.Holiday
	for rows.Next() {
		var h models.Holiday
		err := rows.Scan(&h.ID, &h.Day, &h.Date, &h.Month, &h.DayOfMonth, &h.Year, &h.Occasion, &h.CreatedAt, &h.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan holiday row: %w", err)
		}
		holidays = append(holidays, h)
	}

	return holidays, rows.Err()
}

// GetHolidaysByYear retrieves all holidays for a specific year
func GetHolidaysByYear(year int) ([]models.Holiday, error) {
	query := `
		SELECT id, day, date, month, day_of_month, year, occasion, created_at, updated_at
		FROM holidays
		WHERE year = $1
		ORDER BY month, day_of_month`

	rows, err := DB.Query(query, year)
	if err != nil {
		return nil, fmt.Errorf("failed to query holidays by year: %w", err)
	}
	defer rows.Close()

	var holidays []models.Holiday
	for rows.Next() {
		var h models.Holiday
		err := rows.Scan(&h.ID, &h.Day, &h.Date, &h.Month, &h.DayOfMonth, &h.Year, &h.Occasion, &h.CreatedAt, &h.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan holiday row: %w", err)
		}
		holidays = append(holidays, h)
	}

	return holidays, rows.Err()
}

// GetHolidayByDate retrieves a holiday for a specific date
func GetHolidayByDate(year, month, day int) (*models.Holiday, error) {
	query := `
		SELECT id, day, date, month, day_of_month, year, occasion, created_at, updated_at
		FROM holidays
		WHERE year = $1 AND month = $2 AND day_of_month = $3`

	var h models.Holiday
	err := DB.QueryRow(query, year, month, day).Scan(
		&h.ID, &h.Day, &h.Date, &h.Month, &h.DayOfMonth, &h.Year, &h.Occasion, &h.CreatedAt, &h.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query holiday by date: %w", err)
	}

	return &h, nil
}

// GetNextHoliday retrieves the next holiday after the given date
func GetNextHoliday(afterYear, afterMonth, afterDay int) (*models.Holiday, error) {
	query := `
		SELECT id, day, date, month, day_of_month, year, occasion, created_at, updated_at
		FROM holidays
		WHERE (year > $1) OR (year = $1 AND month > $2) OR (year = $1 AND month = $2 AND day_of_month > $3)
		ORDER BY year, month, day_of_month
		LIMIT 1`

	var h models.Holiday
	err := DB.QueryRow(query, afterYear, afterMonth, afterDay).Scan(
		&h.ID, &h.Day, &h.Date, &h.Month, &h.DayOfMonth, &h.Year, &h.Occasion, &h.CreatedAt, &h.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query next holiday: %w", err)
	}

	return &h, nil
}

// SeedHolidays inserts the initial holiday data (run this once to populate the database)
func SeedHolidays() error {
	holidays := []models.Holiday{
		{Day: "Thursday", Date: "January 1", Month: 1, DayOfMonth: 1, Year: 2026, Occasion: "New Year's Day"},
		{Day: "Thursday", Date: "January 15", Month: 1, DayOfMonth: 15, Year: 2026, Occasion: "George Price Day"},
		{Day: "Monday", Date: "March 9", Month: 3, DayOfMonth: 9, Year: 2026, Occasion: "National Heroes and Benefactor Day"},
		{Day: "Friday", Date: "April 3", Month: 4, DayOfMonth: 3, Year: 2026, Occasion: "Good Friday"},
		{Day: "Saturday", Date: "April 4", Month: 4, DayOfMonth: 4, Year: 2026, Occasion: "Holy Saturday"},
		{Day: "Monday", Date: "April 6", Month: 4, DayOfMonth: 6, Year: 2026, Occasion: "Easter Monday"},
		{Day: "Friday", Date: "May 1", Month: 5, DayOfMonth: 1, Year: 2026, Occasion: "Labour Day"},
		{Day: "Saturday", Date: "August 1", Month: 8, DayOfMonth: 1, Year: 2026, Occasion: "Emancipation Day"},
		{Day: "Thursday", Date: "September 10", Month: 9, DayOfMonth: 10, Year: 2026, Occasion: "St. George's Caye Day"},
		{Day: "Monday", Date: "September 21", Month: 9, DayOfMonth: 21, Year: 2026, Occasion: "Independence Day"},
		{Day: "Monday", Date: "October 12", Month: 10, DayOfMonth: 12, Year: 2026, Occasion: "Indigenous People's Resistance Day"},
		{Day: "Thursday", Date: "November 19", Month: 11, DayOfMonth: 19, Year: 2026, Occasion: "Garifuna Settlement Day"},
		{Day: "Friday", Date: "December 25", Month: 12, DayOfMonth: 25, Year: 2026, Occasion: "Christmas Day"},
		{Day: "Saturday", Date: "December 26", Month: 12, DayOfMonth: 26, Year: 2026, Occasion: "Boxing Day"},
	}

	tx, err := DB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO holidays (day, date, month, day_of_month, year, occasion, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		ON CONFLICT (year, month, day_of_month) DO NOTHING`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, holiday := range holidays {
		_, err = stmt.Exec(holiday.Day, holiday.Date, holiday.Month, holiday.DayOfMonth, holiday.Year, holiday.Occasion)
		if err != nil {
			return fmt.Errorf("failed to insert holiday %s: %w", holiday.Occasion, err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Println("Holiday data seeded successfully")
	return nil
}
