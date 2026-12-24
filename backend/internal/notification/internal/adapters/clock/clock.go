// Package clock supplies wall time, with a debug override for e2e.
package clock

import (
	"fmt"
	"sync"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
)

var _ app.Clock = (*Clock)(nil)

// Clock reads time.Now unless debug set another instant's calendar day.
type Clock struct {
	mu  sync.Mutex
	now time.Time
}

func New() *Clock { return &Clock{} }

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.now.IsZero() {
		return c.now
	}
	return time.Now().UTC()
}

// SetToday pins Now to noon UTC of day. Empty restores real time.
func (c *Clock) SetToday(day string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if day == "" {
		c.now = time.Time{}
		return nil
	}
	parsed, err := time.Parse("2006-01-02", day)
	if err != nil {
		return fmt.Errorf("parse today: %w", err)
	}
	c.now = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 12, 0, 0, 0, time.UTC)
	return nil
}
