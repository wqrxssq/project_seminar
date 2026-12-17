// Package domain holds the content rules: exactly four fixed stories.
package domain

import (
	"errors"
	"fmt"
)

// StoryID names one of the fixed topics.
type StoryID string

const (
	Utilities        StoryID = "utilities"
	ElectricityModes StoryID = "electricity_modes"
	Insurance        StoryID = "insurance"
	Registration     StoryID = "registration"
)

// order is the display order the product promises (PRD WHAT-13).
var order = [...]StoryID{Utilities, ElectricityModes, Insurance, Registration}

var (
	ErrStoryNotFound = errors.New("story not found")
	ErrInvalidDeck   = errors.New("invalid story deck")
)

// Story is one card. Users read it and never edit it.
type Story struct {
	ID    StoryID
	Title string
	Body  string
}

// ParseStoryID accepts only the four known topics.
func ParseStoryID(raw string) (StoryID, error) {
	for _, id := range order {
		if string(id) == raw {
			return id, nil
		}
	}
	return "", fmt.Errorf("%w: %q", ErrStoryNotFound, raw)
}

// Deck is the full set of stories in display order.
type Deck struct {
	stories [len(order)]Story
}

// NewDeck checks the invariant: every topic exactly once, non-empty copy.
// Input order does not matter; the deck is sorted into display order.
func NewDeck(stories []Story) (Deck, error) {
	var d Deck
	if len(stories) != len(order) {
		return d, fmt.Errorf("%w: want %d stories, got %d", ErrInvalidDeck, len(order), len(stories))
	}
	seen := make(map[StoryID]Story, len(stories))
	for _, s := range stories {
		if _, err := ParseStoryID(string(s.ID)); err != nil {
			return d, fmt.Errorf("%w: unknown id %q", ErrInvalidDeck, s.ID)
		}
		if _, dup := seen[s.ID]; dup {
			return d, fmt.Errorf("%w: duplicate id %q", ErrInvalidDeck, s.ID)
		}
		if s.Title == "" || s.Body == "" {
			return d, fmt.Errorf("%w: empty copy for %q", ErrInvalidDeck, s.ID)
		}
		seen[s.ID] = s
	}
	for i, id := range order {
		d.stories[i] = seen[id]
	}
	return d, nil
}

// Stories returns a copy so callers cannot reorder the deck.
func (d Deck) Stories() []Story {
	return append([]Story(nil), d.stories[:]...)
}
