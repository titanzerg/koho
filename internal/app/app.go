package app

import (
	"net/http"
	"os"
	"time"
)

type Options struct {
	WaitSeconds int
	StartOnly   bool
	StopOnly    bool
	EnvPath     string
	Debug       bool
	DayArg      string
	InputPath   string
}

func Run(options Options) {
	_ = loadDotEnv(options.EnvPath)

	ctx := newRequestContext(options.Debug)

	if options.DayArg != "" {
		days, err := parseDayArg(options.DayArg)
		if err != nil {
			fail(err.Error())
		}
		for _, day := range days {
			activityDate, activityDescription, err := printActivities(options.InputPath, day)
			if err != nil {
				if err == errNoActivities {
					continue
				}
				fail(err.Error())
			}
			runWorkSessions(ctx, activityDate, activityDescription)
		}
		return
	}

	taskID := os.Getenv("TASK_ID")
	if !options.StopOnly && taskID == "" {
		fail("TASK_ID is required for start_working")
	}

	if !options.StopOnly {
		_ = startWorking(ctx, ctx.AuthToken, taskID)
	}

	if options.StartOnly {
		return
	}

	if options.WaitSeconds > 0 {
		time.Sleep(time.Duration(options.WaitSeconds) * time.Second)
	}

	stopWorking(ctx, ctx.AuthToken)
}

func newRequestContext(debug bool) RequestContext {
	baseURL := getEnv("KOHO_BASE_URL", "https://tts.koho-online.com")
	cookieHeader := os.Getenv("KOHO_COOKIE")
	if cookieHeader == "" {
		fail("KOHO_COOKIE is required")
	}

	authToken := os.Getenv("AUTH_TOKEN")
	if authToken == "" {
		fail("AUTH_TOKEN is required")
	}
	authToken = normalizeAuthToken(authToken)

	activeCompanyID := os.Getenv("ACTIVE_COMPANY_ID")
	if activeCompanyID == "" {
		fail("ACTIVE_COMPANY_ID is required")
	}

	return RequestContext{
		Client:          &http.Client{Timeout: 20 * time.Second},
		BaseURL:         baseURL,
		Cookie:          cookieHeader,
		AuthToken:       authToken,
		ActiveCompanyID: activeCompanyID,
		Debug:           debug,
	}
}
