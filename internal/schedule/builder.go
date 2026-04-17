package schedule

import (
	"fmt"
	"sort"
	"strings"
)

type Frequency int

const (
	FreqHourly Frequency = iota
	FreqDaily
	FreqWeekly
	FreqMonthly
)

type Builder struct {
	freq       Frequency
	hour       int
	minute     int
	interval   int
	days       map[int]bool
	dayOfMonth int
}

func NewBuilder() *Builder {
	return &Builder{
		freq:     FreqDaily,
		hour:     0,
		minute:   0,
		interval: 1,
		days:     make(map[int]bool),
	}
}

func (b *Builder) SetFrequency(f Frequency)  { b.freq = f }
func (b *Builder) SetHour(h int)             { b.hour = h }
func (b *Builder) SetMinute(m int)           { b.minute = m }
func (b *Builder) SetInterval(n int)         { b.interval = n }
func (b *Builder) SetDayOfMonth(d int)       { b.dayOfMonth = d }

func (b *Builder) ToggleDay(d int) {
	if b.days[d] {
		delete(b.days, d)
	} else {
		b.days[d] = true
	}
}

func (b *Builder) ToCron() string {
	switch b.freq {
	case FreqHourly:
		if b.interval > 1 {
			return fmt.Sprintf("0 */%d * * *", b.interval)
		}
		return "0 * * * *"
	case FreqDaily:
		return fmt.Sprintf("%d %d * * *", b.minute, b.hour)
	case FreqWeekly:
		dayList := b.sortedDays()
		dayStrs := make([]string, len(dayList))
		for i, d := range dayList {
			dayStrs[i] = fmt.Sprintf("%d", d)
		}
		return fmt.Sprintf("%d %d * * %s", b.minute, b.hour, strings.Join(dayStrs, ","))
	case FreqMonthly:
		return fmt.Sprintf("%d %d %d * *", b.minute, b.hour, b.dayOfMonth)
	}
	return ""
}

func (b *Builder) sortedDays() []int {
	days := make([]int, 0, len(b.days))
	for d := range b.days {
		days = append(days, d)
	}
	sort.Ints(days)
	return days
}
