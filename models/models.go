package models

import (
	"fmt"
	"time"
)

// Holiday represents a public holiday in Belize
type Holiday struct {
	ID         int    `json:"id" db:"id"`
	Day        string `json:"day" db:"day"`
	Date       string `json:"date" db:"date"`
	Month      int    `json:"month" db:"month"`
	DayOfMonth int    `json:"day_of_month" db:"day_of_month"`
	Year       int    `json:"year" db:"year"`
	Occasion   string `json:"occasion" db:"occasion"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// FullDate returns the formatted date string
func (h Holiday) FullDate() string {
	return fmt.Sprintf("%s, %d", h.Date, h.Year)
}

// ToTime converts the holiday to a time.Time object
func (h Holiday) ToTime() time.Time {
	return time.Date(h.Year, time.Month(h.Month), h.DayOfMonth, 0, 0, 0, 0, time.Local)
}

// HolidayResponse represents the response structure for holiday data
type HolidayResponse struct {
	Day      string `json:"day"`
	Date     string `json:"date"`
	Occasion string `json:"occasion"`
}

// HolidayRow represents a holiday row for year-based responses
type HolidayRow struct {
	Day      string `json:"day"`
	Date     string `json:"date"`
	Year     int    `json:"year"`
	Occasion string `json:"occasion"`
}

// APIResponse represents a generic API response
type APIResponse struct {
	Year      int         `json:"year,omitempty"`
	Month     string      `json:"month,omitempty"`
	Count     int         `json:"count"`
	Holidays  []HolidayRow `json:"holidays,omitempty"`
	Occasions []string    `json:"occasions,omitempty"`
	Dates     []string    `json:"dates,omitempty"`
	Days      []string    `json:"days,omitempty"`
	Error     string      `json:"error,omitempty"`
	Message   string      `json:"message,omitempty"`
}

// TodayCheckResponse represents the response for today check endpoint
type TodayCheckResponse struct {
	IsHoliday bool        `json:"isHoliday"`
	Date      string      `json:"date"`
	Day       string      `json:"day,omitempty"`
	Occasion  string      `json:"occasion,omitempty"`
	Message   string      `json:"message"`
}

// NextHolidayResponse represents the response for next holiday endpoint
type NextHolidayResponse struct {
	Day      string `json:"day,omitempty"`
	Date     string `json:"date,omitempty"`
	Occasion string `json:"occasion,omitempty"`
	DaysAway int    `json:"daysAway,omitempty"`
	Message  string `json:"message"`
}