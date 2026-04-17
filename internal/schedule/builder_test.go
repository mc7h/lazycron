package schedule

import "testing"

func TestBuilderDailyAt(t *testing.T) {
	b := NewBuilder()
	b.SetFrequency(FreqDaily)
	b.SetHour(14)
	b.SetMinute(0)
	got := b.ToCron()
	want := "0 14 * * *"
	if got != want {
		t.Errorf("ToCron() = %q, want %q", got, want)
	}
}

func TestBuilderWeeklyMondayFriday(t *testing.T) {
	b := NewBuilder()
	b.SetFrequency(FreqWeekly)
	b.SetHour(9)
	b.SetMinute(30)
	b.ToggleDay(1)
	b.ToggleDay(5)
	got := b.ToCron()
	want := "30 9 * * 1,5"
	if got != want {
		t.Errorf("ToCron() = %q, want %q", got, want)
	}
}

func TestBuilderHourlyInterval(t *testing.T) {
	b := NewBuilder()
	b.SetFrequency(FreqHourly)
	b.SetInterval(6)
	got := b.ToCron()
	want := "0 */6 * * *"
	if got != want {
		t.Errorf("ToCron() = %q, want %q", got, want)
	}
}

func TestBuilderMonthly(t *testing.T) {
	b := NewBuilder()
	b.SetFrequency(FreqMonthly)
	b.SetDayOfMonth(15)
	b.SetHour(3)
	b.SetMinute(0)
	got := b.ToCron()
	want := "0 3 15 * *"
	if got != want {
		t.Errorf("ToCron() = %q, want %q", got, want)
	}
}
