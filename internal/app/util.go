package app

import (
	"net/url"
	"strconv"
	"strings"
	"time"
)

func epochMillis() string {
	return strconv.FormatInt(time.Now().UnixMilli(), 10)
}

func normalizeAuthToken(token string) string {
	if strings.Contains(token, "%") {
		decoded, err := url.QueryUnescape(token)
		if err == nil && decoded != "" {
			return decoded
		}
	}
	return token
}
