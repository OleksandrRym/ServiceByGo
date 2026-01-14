package computed

import (
	"time"
)

const (
	HOURS       = 24
	TARGET_YEAR = 2027
)

type ComputedServiceImpl struct {
}

func (s *ComputedServiceImpl) DaysBefore() int64 {
	d := time.Date(TARGET_YEAR, time.January, 1, 0, 0, 0, 0, time.UTC)
	dur := time.Until(d)
	return int64(dur.Hours()) / HOURS
}
