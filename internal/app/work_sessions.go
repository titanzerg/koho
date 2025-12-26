package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type WorkSessionConfig struct {
	TaskID         string
	CustomerID     string
	RateLevelID    string
	PricePerHour   string
	Token          string
	MorningStart   string
	MorningEnd     string
	AfternoonStart string
	AfternoonEnd   string
}

func runWorkSessions(ctx RequestContext, workDate time.Time, description string) {
	config := loadWorkSessionConfig(os.Getenv("TASK_ID"), ctx.AuthToken)

	slots := []struct {
		label     string
		startTime string
		endTime   string
	}{
		{
			label:     "AM",
			startTime: config.MorningStart,
			endTime:   config.MorningEnd,
		},
		{
			label:     "PM",
			startTime: config.AfternoonStart,
			endTime:   config.AfternoonEnd,
		},
	}

	for _, slot := range slots {
		sessionID := startWorking(ctx, config.Token, config.TaskID)
		stopWorking(ctx, config.Token)
		updateWorkSession(ctx, config, sessionID, workDate, slot.startTime, slot.endTime, description, slot.label)
		confirmWorkSession(ctx, config.Token, sessionID, slot.label)
	}
}

func loadWorkSessionConfig(defaultTaskID, defaultToken string) WorkSessionConfig {
	taskID := getEnv("WORK_SESSION_TASK_ID", defaultTaskID)
	if taskID == "" {
		fail("WORK_SESSION_TASK_ID or TASK_ID is required")
	}
	customerID := os.Getenv("WORK_SESSION_CUSTOMER_ID")
	if customerID == "" {
		fail("WORK_SESSION_CUSTOMER_ID is required")
	}
	rateLevelID := os.Getenv("WORK_SESSION_RATE_LEVEL_ID")
	if rateLevelID == "" {
		fail("WORK_SESSION_RATE_LEVEL_ID is required")
	}
	pricePerHour := os.Getenv("WORK_SESSION_PRICE_PER_HOUR")
	if pricePerHour == "" {
		fail("WORK_SESSION_PRICE_PER_HOUR is required")
	}

	token := normalizeAuthToken(getEnv("WORK_SESSION_AUTH_TOKEN", defaultToken))

	return WorkSessionConfig{
		TaskID:         taskID,
		CustomerID:     customerID,
		RateLevelID:    rateLevelID,
		PricePerHour:   pricePerHour,
		Token:          token,
		MorningStart:   getEnv("WORK_SESSION_MORNING_START", "8:00"),
		MorningEnd:     getEnv("WORK_SESSION_MORNING_END", "12:00"),
		AfternoonStart: getEnv("WORK_SESSION_AFTERNOON_START", "13:00"),
		AfternoonEnd:   getEnv("WORK_SESSION_AFTERNOON_END", "17:00"),
	}
}

func startWorking(ctx RequestContext, authToken, taskID string) int64 {
	startURL := buildURL(ctx.BaseURL+"/start_working", url.Values{
		"task_id":            []string{taskID},
		"ajax":               []string{"true"},
		"active_company_id":  []string{ctx.ActiveCompanyID},
		"authenticity_token": []string{authToken},
		"send_json":          []string{"true"},
		"_":                  []string{epochMillis()},
	})
	body, status := doRequest(ctx, "START", http.MethodGet, startURL, nil, "")
	if status < 200 || status >= 300 {
		fail("start_working failed")
	}

	var payload struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		fail("start_working response parse failed")
	}
	if payload.ID == 0 {
		fail("start_working response missing id")
	}
	return payload.ID
}

func stopWorking(ctx RequestContext, authToken string) {
	stopURL := buildURL(ctx.BaseURL+"/timetracker/stop_working", url.Values{
		"ajax":               []string{"true"},
		"active_company_id":  []string{ctx.ActiveCompanyID},
		"authenticity_token": []string{authToken},
		"send_json":          []string{"false"},
		"_":                  []string{epochMillis()},
	})
	_, _ = doRequest(ctx, "STOP", http.MethodGet, stopURL, nil, "")
}

func updateWorkSession(ctx RequestContext, config WorkSessionConfig, sessionID int64, workDate time.Time, startTime, endTime, description, label string) {
	hours, err := durationHours(startTime, endTime)
	if err != nil {
		fail(err.Error())
	}

	form := url.Values{}
	form.Set("_method", "patch")
	form.Set("authenticity_token", config.Token)
	form.Set("work_session[confirmed]", getEnv("WORK_SESSION_CONFIRMED", "false"))
	form.Set("work_session[invoicing_type]", getEnv("WORK_SESSION_INVOICING_TYPE", "invoicable"))
	form.Set("work_session[date]", workDate.Format("02.01.2006"))
	form.Set("work_session[start]", startTime)
	form.Set("work_session[end]", endTime)
	form.Set("work_session[invoice_hours_and_minutes]", hours)
	form.Set("work_session[internal_hours_and_minutes]", hours)
	form.Set("work_session[customer_id]", config.CustomerID)
	form.Set("work_session[task_id]", config.TaskID)
	form.Set("work_session[rate_level_id]", config.RateLevelID)
	form.Set("work_session[invoice_price_per_hour]", config.PricePerHour)
	form.Set("work_session[invoice_description]", description)
	form.Set("work_session[attention]", getEnv("WORK_SESSION_ATTENTION", "false"))
	form.Set("work_session[description]", "")
	form.Set("work_session[assignment_id]", getEnv("WORK_SESSION_ASSIGNMENT_ID", ""))
	addEmptyProducts(form, 10)
	form.Set("ajax", "true")
	form.Set("active_company_id", ctx.ActiveCompanyID)

	endpoint := fmt.Sprintf("%s/work_sessions/%d", ctx.BaseURL, sessionID)
	_, status := doRequest(ctx, "PATCH-"+label, http.MethodPost, endpoint, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded; charset=UTF-8")
	if status < 200 || status >= 300 {
		fail("work_session update failed for " + label)
	}
}

func confirmWorkSession(ctx RequestContext, authToken string, sessionID int64, label string) {
	confirmURL := buildURL(fmt.Sprintf("%s/work_sessions/%d/confirm", ctx.BaseURL, sessionID), url.Values{
		"ajax":               []string{"true"},
		"active_company_id":  []string{ctx.ActiveCompanyID},
		"authenticity_token": []string{authToken},
		"_":                  []string{epochMillis()},
	})
	_, status := doRequest(ctx, "CONFIRM-"+label, http.MethodGet, confirmURL, nil, "")
	if status < 200 || status >= 300 {
		fail("work_session confirm failed for " + label)
	}
}

func durationHours(start, end string) (string, error) {
	startMinutes, err := minutesFromTime(start)
	if err != nil {
		return "", err
	}
	endMinutes, err := minutesFromTime(end)
	if err != nil {
		return "", err
	}
	diff := endMinutes - startMinutes
	if diff < 0 {
		return "", fmt.Errorf("invalid time range: %s-%s", start, end)
	}
	return fmt.Sprintf("%d:%02d", diff/60, diff%60), nil
}

func minutesFromTime(value string) (int, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("invalid time format: %s", value)
	}
	hours, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, fmt.Errorf("invalid time format: %s", value)
	}
	minutes, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, fmt.Errorf("invalid time format: %s", value)
	}
	if minutes < 0 || minutes > 59 {
		return 0, fmt.Errorf("invalid time format: %s", value)
	}
	return hours*60 + minutes, nil
}

func addEmptyProducts(values url.Values, count int) {
	for i := 0; i < count; i++ {
		prefix := fmt.Sprintf("work_session[products_attributes][%d]", i)
		values.Set(prefix+"[name]", "")
		values.Set(prefix+"[count]", "")
		values.Set(prefix+"[price]", "")
		values.Set(prefix+"[cost]", "")
		values.Set(prefix+"[description]", "")
		values.Set(prefix+"[_destroy]", "")
		values.Set(prefix+"[vat]", "")
		values.Set(prefix+"[discount_percentage]", "")
		values.Set(prefix+"[discount_lump_sum]", "")
		values.Set(prefix+"[product_type_id]", "")
		values.Set(prefix+"[monthly]", "")
		values.Set(prefix+"[id]", "")
	}
}
