package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
)

func fullSet() []domain.Story {
	return []domain.Story{
		{ID: domain.Registration, Title: "r", Body: "r"},
		{ID: domain.Utilities, Title: "u", Body: "u"},
		{ID: domain.Insurance, Title: "i", Body: "i"},
		{ID: domain.ElectricityModes, Title: "e", Body: "e"},
	}
}

func TestNewDeckSortsIntoDisplayOrder(t *testing.T) {
	t.Parallel()
	deck, err := domain.NewDeck(fullSet())
	require.NoError(t, err)

	var ids []domain.StoryID
	for _, s := range deck.Stories() {
		ids = append(ids, s.ID)
	}
	assert.Equal(t, []domain.StoryID{
		domain.Utilities, domain.ElectricityModes, domain.Insurance, domain.Registration,
	}, ids)
}

func TestNewDeckRejectsBrokenSets(t *testing.T) {
	t.Parallel()
	tests := map[string]func([]domain.Story) []domain.Story{
		"three stories": func(s []domain.Story) []domain.Story { return s[:3] },
		"five stories":  func(s []domain.Story) []domain.Story { return append(s, s[0]) },
		"duplicate id":  func(s []domain.Story) []domain.Story { s[1].ID = s[0].ID; return s },
		"unknown id":    func(s []domain.Story) []domain.Story { s[0].ID = "taxes"; return s },
		"empty title":   func(s []domain.Story) []domain.Story { s[2].Title = ""; return s },
		"empty body":    func(s []domain.Story) []domain.Story { s[3].Body = ""; return s },
		"no stories":    func([]domain.Story) []domain.Story { return nil },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := domain.NewDeck(mutate(fullSet()))
			assert.ErrorIs(t, err, domain.ErrInvalidDeck)
		})
	}
}

func TestStoriesReturnsCopy(t *testing.T) {
	t.Parallel()
	deck, err := domain.NewDeck(fullSet())
	require.NoError(t, err)

	got := deck.Stories()
	got[0].Title = "changed"
	assert.NotEqual(t, "changed", deck.Stories()[0].Title)
}

func TestParseStoryID(t *testing.T) {
	t.Parallel()
	id, err := domain.ParseStoryID("insurance")
	require.NoError(t, err)
	assert.Equal(t, domain.Insurance, id)

	_, err = domain.ParseStoryID("Insurance")
	assert.ErrorIs(t, err, domain.ErrStoryNotFound)
}
