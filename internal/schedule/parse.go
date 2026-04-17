package schedule

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseToCron(input string) (string, error) {
	input = strings.TrimSpace(strings.ToLower(input))
	if input == "" {
		return "", fmt.Errorf("empty schedule input")
	}

	tokens := strings.Fields(input)

	if tokens[0] == "every" {
		return parseEvery(tokens[1:])
	}

	if result, err := parseOrdinalMonthly(tokens); err == nil {
		return result, nil
	}

	return "", fmt.Errorf("could not parse schedule: %q. Try something like 'every day at 2pm' or 'every 5 minutes'", input)
}

func parseEvery(tokens []string) (string, error) {
	if len(tokens) == 0 {
		return "", fmt.Errorf("expected schedule after 'every'")
	}

	switch tokens[0] {
	case "day":
		return parseDayAt(tokens[1:])
	case "weekday":
		return parseWeekdayAt(tokens[1:])
	case "hour":
		return "0 * * * *", nil
	case "minute":
		return "* * * * *", nil
	}

	if n, unit, ok := parseIntervalTokens(tokens); ok {
		return formatInterval(n, unit)
	}

	if days, rest, ok := parseDayNames(tokens); ok {
		return parseDaysAt(days, rest)
	}

	return "", fmt.Errorf("could not parse: 'every %s'", strings.Join(tokens, " "))
}

func parseDayAt(tokens []string) (string, error) {
	if len(tokens) < 2 || tokens[0] != "at" {
		return "", fmt.Errorf("expected 'at <time>' after 'every day'")
	}
	hour, minute, err := parseTime(tokens[1])
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d %d * * *", minute, hour), nil
}

func parseWeekdayAt(tokens []string) (string, error) {
	if len(tokens) < 2 || tokens[0] != "at" {
		return "", fmt.Errorf("expected 'at <time>' after 'every weekday'")
	}
	hour, minute, err := parseTime(tokens[1])
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d %d * * 1-5", minute, hour), nil
}

func parseDaysAt(days []int, tokens []string) (string, error) {
	if len(tokens) < 2 || tokens[0] != "at" {
		return "", fmt.Errorf("expected 'at <time>' after day names")
	}
	hour, minute, err := parseTime(tokens[1])
	if err != nil {
		return "", err
	}
	dayStrs := make([]string, len(days))
	for i, d := range days {
		dayStrs[i] = strconv.Itoa(d)
	}
	return fmt.Sprintf("%d %d * * %s", minute, hour, strings.Join(dayStrs, ",")), nil
}

func parseIntervalTokens(tokens []string) (int, string, bool) {
	if len(tokens) < 2 {
		return 0, "", false
	}
	n, err := strconv.Atoi(tokens[0])
	if err != nil {
		return 0, "", false
	}
	unit := strings.TrimSuffix(tokens[1], "s")
	if unit == "minute" || unit == "hour" {
		return n, unit, true
	}
	return 0, "", false
}

func formatInterval(n int, unit string) (string, error) {
	switch unit {
	case "minute":
		return fmt.Sprintf("*/%d * * * *", n), nil
	case "hour":
		return fmt.Sprintf("0 */%d * * *", n), nil
	default:
		return "", fmt.Errorf("unsupported interval unit: %s", unit)
	}
}

var dayMap = map[string]int{
	"sunday": 0, "monday": 1, "tuesday": 2, "wednesday": 3,
	"thursday": 4, "friday": 5, "saturday": 6,
	"sun": 0, "mon": 1, "tue": 2, "wed": 3,
	"thu": 4, "fri": 5, "sat": 6,
}

func parseDayNames(tokens []string) ([]int, []string, bool) {
	var days []int
	i := 0
	for i < len(tokens) {
		name := tokens[i]
		if d, ok := dayMap[name]; ok {
			days = append(days, d)
			i++
			if i < len(tokens) && tokens[i] == "and" {
				i++
			}
		} else {
			break
		}
	}
	if len(days) == 0 {
		return nil, nil, false
	}
	return days, tokens[i:], true
}

func parseOrdinalMonthly(tokens []string) (string, error) {
	if len(tokens) < 5 {
		return "", fmt.Errorf("not a monthly pattern")
	}
	day, err := parseOrdinal(tokens[0])
	if err != nil {
		return "", err
	}
	if tokens[1] != "of" || tokens[2] != "the" || tokens[3] != "month" {
		return "", fmt.Errorf("expected 'of the month'")
	}
	if len(tokens) < 6 || tokens[4] != "at" {
		return "", fmt.Errorf("expected 'at <time>'")
	}
	hour, minute, err := parseTime(tokens[5])
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d %d %d * *", minute, hour, day), nil
}

func parseOrdinal(s string) (int, error) {
	s = strings.TrimRight(s, "stndrdth")
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid ordinal: %s", s)
	}
	if n < 1 || n > 31 {
		return 0, fmt.Errorf("day out of range: %d", n)
	}
	return n, nil
}

func parseTime(s string) (int, int, error) {
	s = strings.ToLower(s)

	switch s {
	case "midnight":
		return 0, 0, nil
	case "noon":
		return 12, 0, nil
	}

	isPM := strings.HasSuffix(s, "pm")
	isAM := strings.HasSuffix(s, "am")
	s = strings.TrimSuffix(strings.TrimSuffix(s, "pm"), "am")

	parts := strings.SplitN(s, ":", 2)
	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid time: %s", s)
	}

	minute := 0
	if len(parts) == 2 {
		minute, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, 0, fmt.Errorf("invalid minutes: %s", parts[1])
		}
	}

	if isPM && hour != 12 {
		hour += 12
	}
	if isAM && hour == 12 {
		hour = 0
	}

	return hour, minute, nil
}
