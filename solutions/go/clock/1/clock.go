package clock

import "fmt"

const minutesPerDay = 24 * 60

type Clock struct {
	h, m int
}

func New(h, m int) Clock {
	totalMinutes := (h*60 + m) % minutesPerDay
	if totalMinutes < 0 {
		totalMinutes += minutesPerDay
	}

	return Clock{
		h: totalMinutes / 60,
		m: totalMinutes % 60,
	}
}

func (c Clock) Add(m int) Clock {
	return New(c.h, c.m+m)
}

func (c Clock) Subtract(m int) Clock {
	return New(c.h, c.m-m)
}

func (c Clock) String() string {
	return fmt.Sprintf("%02d:%02d", c.h, c.m)
}