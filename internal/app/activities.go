package app

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

var errNoActivities = fmt.Errorf("no activities")

func printActivities(path string, day int) (time.Time, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return time.Time{}, "", err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	var selectedDate time.Time
	var activities []string
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return time.Time{}, "", err
		}
		if len(record) < 6 {
			continue
		}
		dateText := strings.TrimSpace(record[0])
		if dateText == "" {
			continue
		}
		dateValue, err := time.Parse("1/2/2006", dateText)
		if err != nil {
			continue
		}
		if dateValue.Day() != day {
			continue
		}
		if selectedDate.IsZero() {
			selectedDate = dateValue
		}
		activity := strings.TrimSpace(record[5])
		if activity == "" {
			continue
		}
		activities = append(activities, activity)
	}

	if selectedDate.IsZero() || len(activities) == 0 {
		return time.Time{}, "", errNoActivities
	}

	for _, activity := range activities {
		fmt.Println(activity)
	}

	return selectedDate, strings.Join(activities, "\n"), nil
}

func parseDayArg(value string) ([]int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, fmt.Errorf("day value is empty")
	}
	if strings.Contains(value, "-") {
		parts := strings.Split(value, "-")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid day range: %s", value)
		}
		start, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return nil, fmt.Errorf("invalid day range: %s", value)
		}
		end, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return nil, fmt.Errorf("invalid day range: %s", value)
		}
		if start <= 0 || end <= 0 || end < start {
			return nil, fmt.Errorf("invalid day range: %s", value)
		}
		var days []int
		for day := start; day <= end; day++ {
			days = append(days, day)
		}
		return days, nil
	}
	day, err := strconv.Atoi(value)
	if err != nil || day <= 0 {
		return nil, fmt.Errorf("invalid day: %s", value)
	}
	return []int{day}, nil
}
