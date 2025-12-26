package app

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type RequestContext struct {
	Client          *http.Client
	BaseURL         string
	Cookie          string
	AuthToken       string
	ActiveCompanyID string
	Debug           bool
}

func doRequest(ctx RequestContext, label, method, url string, body io.Reader, contentType string) ([]byte, int) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		fail(err.Error())
	}
	req.Header.Set("Cookie", ctx.Cookie)
	req.Header.Set("Accept", getEnv("KOHO_ACCEPT", "*/*"))
	req.Header.Set("Accept-Language", getEnv("KOHO_ACCEPT_LANGUAGE", "en-US,en;q=0.9"))
	req.Header.Set("Referer", getEnv("KOHO_REFERER", "https://tts.koho-online.com/"))
	req.Header.Set("User-Agent", getEnv("KOHO_USER_AGENT", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36"))
	req.Header.Set("X-Requested-With", getEnv("KOHO_X_REQUESTED_WITH", "XMLHttpRequest"))
	if csrf := os.Getenv("KOHO_CSRF_TOKEN"); csrf != "" {
		req.Header.Set("X-CSRF-Token", normalizeAuthToken(csrf))
	}
	if origin := os.Getenv("KOHO_ORIGIN"); origin != "" {
		req.Header.Set("Origin", origin)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	for key, values := range getExtraHeaders() {
		for _, val := range values {
			req.Header.Add(key, val)
		}
	}

	if ctx.Debug {
		printDebugRequest(req)
	}

	resp, err := ctx.Client.Do(req)
	if err != nil {
		fail(err.Error())
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	fmt.Printf("%s %s\n", label, resp.Status)
	if len(bodyBytes) > 0 {
		fmt.Printf("%s\n", strings.TrimSpace(string(bodyBytes)))
	}
	return bodyBytes, resp.StatusCode
}

func buildURL(base string, params url.Values) string {
	return base + "?" + params.Encode()
}

func printDebugRequest(req *http.Request) {
	fmt.Printf("DEBUG %s %s\n", req.Method, req.URL.String())
	for key, values := range req.Header {
		if strings.EqualFold(key, "Cookie") {
			fmt.Printf("DEBUG %s: %s\n", key, redactCookie(strings.Join(values, "; ")))
			continue
		}
		fmt.Printf("DEBUG %s: %s\n", key, strings.Join(values, "; "))
	}
}

func redactCookie(cookieHeader string) string {
	parts := strings.Split(cookieHeader, ";")
	for i, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		name, _, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		parts[i] = name + "=<redacted>"
	}
	return strings.Join(parts, "; ")
}

func getExtraHeaders() map[string][]string {
	headers := make(map[string][]string)

	if raw := os.Getenv("KOHO_HEADERS"); raw != "" {
		for _, entry := range strings.Split(raw, "||") {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}
			key, val, ok := strings.Cut(entry, ":")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			val = strings.TrimSpace(val)
			if key != "" && val != "" {
				headers[key] = append(headers[key], val)
			}
		}
	}

	for _, env := range os.Environ() {
		key, val, ok := strings.Cut(env, "=")
		if !ok || !strings.HasPrefix(key, "KOHO_HEADER_") {
			continue
		}
		headerKey, headerVal, ok := strings.Cut(val, ":")
		if !ok {
			continue
		}
		headerKey = strings.TrimSpace(headerKey)
		headerVal = strings.TrimSpace(headerVal)
		if headerKey != "" && headerVal != "" {
			headers[headerKey] = append(headers[headerKey], headerVal)
		}
	}

	return headers
}
