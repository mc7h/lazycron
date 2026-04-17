package schedule

import "testing"

func TestParseEveryDayAtTime(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"every day at 2am", "0 2 * * *"},
		{"every day at 2:30pm", "30 14 * * *"},
		{"every day at midnight", "0 0 * * *"},
		{"every day at noon", "0 12 * * *"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := ParseToCron(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result != tt.want {
				t.Errorf("ParseToCron(%q) = %q, want %q", tt.input, result, tt.want)
			}
		})
	}
}

func TestParseEveryWeekday(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"every weekday at 3pm", "0 15 * * 1-5"},
		{"every weekday at 9:30am", "30 9 * * 1-5"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := ParseToCron(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result != tt.want {
				t.Errorf("ParseToCron(%q) = %q, want %q", tt.input, result, tt.want)
			}
		})
	}
}

func TestParseEverySpecificDay(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"every monday at 9am", "0 9 * * 1"},
		{"every friday at 5pm", "0 17 * * 5"},
		{"every sunday at 8am", "0 8 * * 0"},
		{"every monday and friday at 9:30", "30 9 * * 1,5"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := ParseToCron(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result != tt.want {
				t.Errorf("ParseToCron(%q) = %q, want %q", tt.input, result, tt.want)
			}
		})
	}
}

func TestParseEveryInterval(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"every 5 minutes", "*/5 * * * *"},
		{"every 2 hours", "0 */2 * * *"},
		{"every 6 hours", "0 */6 * * *"},
		{"every hour", "0 * * * *"},
		{"every minute", "* * * * *"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := ParseToCron(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result != tt.want {
				t.Errorf("ParseToCron(%q) = %q, want %q", tt.input, result, tt.want)
			}
		})
	}
}

func TestParseMonthlyOrdinal(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"1st of the month at midnight", "0 0 1 * *"},
		{"15th of the month at 3pm", "0 15 15 * *"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := ParseToCron(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result != tt.want {
				t.Errorf("ParseToCron(%q) = %q, want %q", tt.input, result, tt.want)
			}
		})
	}
}

func TestParseInvalidInput(t *testing.T) {
	inputs := []string{
		"",
		"hello world",
		"run at sometime",
		"every flurpday at 3pm",
	}
	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			_, err := ParseToCron(input)
			if err == nil {
				t.Errorf("ParseToCron(%q) should return error", input)
			}
		})
	}
}
