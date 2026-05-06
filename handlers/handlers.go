package handlers

import (
	"belize-holidays-api/database"
	"belize-holidays-api/errors"
	"belize-holidays-api/models"
	"belize-holidays-api/utils"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// HandleThisMonth handles GET /api/holidays/this-month and /api/holidays/current-month
func HandleThisMonth(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	holidays, err := database.GetHolidaysByMonth(now.Year(), int(now.Month()))
	if err != nil {
		errors.SendError(w, errors.InternalServerError("Failed to fetch holidays"))
		return
	}

	rows := make([]models.HolidayResponse, len(holidays))
	for i, h := range holidays {
		rows[i] = models.HolidayResponse{
			Day:      h.Day,
			Date:     h.FullDate(),
			Occasion: h.Occasion,
		}
	}

	response := models.APIResponse{
		Year:     now.Year(),
		Month:    now.Format("January"),
		Count:    len(rows),
		Holidays: convertToHolidayRows(holidays),
	}

	utils.WriteJSON(w, http.StatusOK, response)
}

// HandleNextMonth handles GET /api/holidays/next-month
func HandleNextMonth(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	next := now.AddDate(0, 1, 0)
	holidays, err := database.GetHolidaysByMonth(next.Year(), int(next.Month()))
	if err != nil {
		errors.SendError(w, errors.InternalServerError("Failed to fetch holidays"))
		return
	}

	response := models.APIResponse{
		Year:     next.Year(),
		Month:    next.Format("January"),
		Count:    len(holidays),
		Holidays: convertToHolidayRows(holidays),
	}

	utils.WriteJSON(w, http.StatusOK, response)
}

// HandleOccasions handles GET /api/holidays/occasions
func HandleOccasions(w http.ResponseWriter, r *http.Request) {
	yearStr := r.URL.Query().Get("year")
	var year int
	if yearStr != "" {
		var err error
		year, err = strconv.Atoi(yearStr)
		if err != nil || !utils.ValidYear(year) {
			errors.SendError(w, errors.InvalidYearRangeError(year))
			return
		}
	} else {
		year = 2026
	}
	holidays, err := database.GetHolidaysByYear(year)
	if err != nil {
		errors.SendError(w, errors.InternalServerError("Failed to fetch holidays"))
		return
	}

	occasions := make([]string, len(holidays))
	for i, h := range holidays {
		occasions[i] = h.Occasion
	}

	response := models.APIResponse{
		Year:      year,
		Count:     len(occasions),
		Occasions: occasions,
	}

	utils.WriteJSON(w, http.StatusOK, response)
}

// HandleDates handles GET /api/holidays/dates
func HandleDates(w http.ResponseWriter, r *http.Request) {
	yearStr := r.URL.Query().Get("year")
	var year int
	if yearStr != "" {
		var err error
		year, err = strconv.Atoi(yearStr)
		if err != nil || !utils.ValidYear(year) {
			errors.SendError(w, errors.InvalidYearRangeError(year))
			return
		}
	} else {
		year = 2026
	}
	holidays, err := database.GetHolidaysByYear(year)
	if err != nil {
		errors.SendError(w, errors.InternalServerError("Failed to fetch holidays"))
		return
	}

	dates := make([]string, len(holidays))
	for i, h := range holidays {
		dates[i] = h.FullDate()
	}

	response := models.APIResponse{
		Year:  year,
		Count: len(dates),
		Dates: dates,
	}

	utils.WriteJSON(w, http.StatusOK, response)
}

// HandleDays handles GET /api/holidays/days
func HandleDays(w http.ResponseWriter, r *http.Request) {
	yearStr := r.URL.Query().Get("year")
	var year int
	if yearStr != "" {
		var err error
		year, err = strconv.Atoi(yearStr)
		if err != nil || !utils.ValidYear(year) {
			errors.SendError(w, errors.InvalidYearRangeError(year))
			return
		}
	} else {
		year = 2026
	}
	holidays, err := database.GetHolidaysByYear(year)
	if err != nil {
		errors.SendError(w, errors.InternalServerError("Failed to fetch holidays"))
		return
	}

	days := make([]string, len(holidays))
	for i, h := range holidays {
		days[i] = h.Day
	}

	response := models.APIResponse{
		Year:  year,
		Count: len(days),
		Days:  days,
	}

	utils.WriteJSON(w, http.StatusOK, response)
}

// HandleTodayCheck handles GET /api/holidays/today-check
func HandleTodayCheck(w http.ResponseWriter, r *http.Request) {
	now := utils.TodayMidnight()
	year, month, day := now.Date()

	holiday, err := database.GetHolidayByDate(year, int(month), day)
	if err != nil {
		errors.SendError(w, errors.InternalServerError("Failed to check today's holiday"))
		return
	}

	if holiday != nil {
		response := models.TodayCheckResponse{
			IsHoliday: true,
			Date:      holiday.FullDate(),
			Day:       holiday.Day,
			Occasion:  holiday.Occasion,
			Message:   fmt.Sprintf("Congratulations! Today is %s. You deserve a break — enjoy every moment of it!", holiday.Occasion),
		}
		utils.WriteJSON(w, http.StatusOK, response)
		return
	}

	response := models.TodayCheckResponse{
		IsHoliday: false,
		Date:      now.Format("Monday, January 2, 2006"),
		Occasion:  "",
		Message:   "Not a holiday today — but I know you need a break. Hold on just a little bit longer, you've got this!",
	}
	utils.WriteJSON(w, http.StatusOK, response)
}

// HandleNext handles GET /api/holidays/next
func HandleNext(w http.ResponseWriter, r *http.Request) {
	now := utils.TodayMidnight()
	year, month, day := now.Date()

	holiday, err := database.GetNextHoliday(year, int(month), day)
	if err != nil {
		errors.SendError(w, errors.InternalServerError("Failed to fetch next holiday"))
		return
	}

	if holiday != nil {
		diff := int(holiday.ToTime().Sub(now).Hours() / 24)
		response := models.NextHolidayResponse{
			Day:      holiday.Day,
			Date:     holiday.FullDate(),
			Occasion: holiday.Occasion,
			DaysAway: diff,
			Message:  fmt.Sprintf("The next holiday is %s on %s (%d day(s) away).", holiday.Occasion, holiday.FullDate(), diff),
		}
		utils.WriteJSON(w, http.StatusOK, response)
		return
	}

	response := models.NextHolidayResponse{
		Message: "No more holidays remaining in our database for this year.",
	}
	utils.WriteJSON(w, http.StatusOK, response)
}

// HandleByYear handles GET /api/holidays/year/{year}
func HandleByYear(w http.ResponseWriter, r *http.Request) {
	const prefix = "/api/holidays/year/"
	yearStr := strings.TrimPrefix(r.URL.Path, prefix)
	if yearStr == "" || yearStr == "/" {
		errors.SendError(w, errors.InvalidYearError(yearStr))
		return
	}

	// strip any trailing slash or query string from the year path
	yearStr = strings.TrimSuffix(yearStr, "/")
	if idx := strings.Index(yearStr, "?"); idx >= 0 {
		yearStr = yearStr[:idx]
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		errors.SendError(w, errors.InvalidYearError(yearStr))
		return
	}

	if !utils.ValidYear(year) {
		errors.SendError(w, errors.InvalidYearRangeError(year))
		return
	}

	holidays, err := database.GetHolidaysByYear(year)
	if err != nil {
		errors.SendError(w, errors.InternalServerError("Failed to fetch holidays"))
		return
	}

	if len(holidays) == 0 {
		errors.SendError(w, errors.NoDataForYearError(year))
		return
	}

	response := models.APIResponse{
		Year:     year,
		Count:    len(holidays),
		Holidays: convertToHolidayRows(holidays),
	}

	utils.WriteJSON(w, http.StatusOK, response)
}

// convertToHolidayRows converts holidays to HolidayRow format
func convertToHolidayRows(holidays []models.Holiday) []models.HolidayRow {
	rows := make([]models.HolidayRow, len(holidays))
	for i, h := range holidays {
		rows[i] = models.HolidayRow{
			Day:      h.Day,
			Date:     h.Date,
			Year:     h.Year,
			Occasion: h.Occasion,
		}
	}
	return rows
}