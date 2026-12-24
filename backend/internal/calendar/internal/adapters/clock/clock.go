// Package clock supplies the calendar day, with a debug override for e2e.
package clock

import (
	"sync"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

var _ app.Clock = (*Clock)(nil)

// Clock reads UTC today unless debug set another day.
type Clock struct {
	mu    sync.Mutex
	today domain.Date
}

func New() *Clock { return &Clock{} }

func (c *Clock) Today() domain.Date {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.today != "" {
		return c.today
	}
	return domain.Date(time.Now().UTC().Format("2006-01-02"))
}

func (c *Clock) Now() time.Time {
	today := c.Today()
	parsed, err := time.Parse("2006-01-02", string(today))
	if err != nil {
		return time.Now().UTC()
	}
	now := time.Now().UTC()
	return time.Date(parsed.Year(), parsed.Month(), parsed.Day(), now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), time.UTC)
}

// SetToday overrides the calendar day for local debug. Empty restores real time.
func (c *Clock) SetToday(day domain.Date) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.today = day
}
