package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
)

type fakeRepo struct {
	stories []domain.Story
	err     error
}

func (f *fakeRepo) ListStories(context.Context) ([]domain.Story, error) {
	return f.stories, f.err
}

func (f *fakeRepo) GetStory(_ context.Context, id domain.StoryID) (domain.Story, error) {
	if f.err != nil {
		return domain.Story{}, f.err
	}
	for _, s := range f.stories {
		if s.ID == id {
			return s, nil
		}
	}
	return domain.Story{}, domain.ErrStoryNotFound
}

var seed = []domain.Story{
	{ID: domain.Insurance, Title: "i", Body: "i"},
	{ID: domain.Utilities, Title: "u", Body: "u"},
	{ID: domain.Registration, Title: "r", Body: "r"},
	{ID: domain.ElectricityModes, Title: "e", Body: "e"},
}

func TestListStories(t *testing.T) {
	t.Parallel()
	got, err := app.NewListStories(&fakeRepo{stories: seed}).Handle(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 4)
	assert.Equal(t, domain.Utilities, got[0].ID)
}

func TestListStoriesRejectsPartialSeed(t *testing.T) {
	t.Parallel()
	_, err := app.NewListStories(&fakeRepo{stories: seed[:3]}).Handle(t.Context())
	assert.ErrorIs(t, err, domain.ErrInvalidDeck)
}

func TestListStoriesWrapsRepoError(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	_, err := app.NewListStories(&fakeRepo{err: boom}).Handle(t.Context())
	assert.ErrorIs(t, err, boom)
}

func TestGetStory(t *testing.T) {
	t.Parallel()
	uc := app.NewGetStory(&fakeRepo{stories: seed})

	got, err := uc.Handle(t.Context(), "registration")
	require.NoError(t, err)
	assert.Equal(t, "r", got.Title)

	_, err = uc.Handle(t.Context(), "taxes")
	assert.ErrorIs(t, err, domain.ErrStoryNotFound)
}

type immediateTx struct{}

func (immediateTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeAnnouncer struct {
	ids []domain.StoryID
	err error
}

func (f *fakeAnnouncer) AnnounceReady(_ context.Context, storyIDs []domain.StoryID) error {
	f.ids = append([]domain.StoryID(nil), storyIDs...)
	return f.err
}

func TestAnnounceDeck(t *testing.T) {
	t.Parallel()
	ann := &fakeAnnouncer{}
	err := app.NewAnnounceDeck(&fakeRepo{stories: seed}, immediateTx{}, ann).Handle(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []domain.StoryID{
		domain.Utilities, domain.ElectricityModes, domain.Insurance, domain.Registration,
	}, ann.ids)
}

func TestAnnounceDeckRejectsPartialSeed(t *testing.T) {
	t.Parallel()
	ann := &fakeAnnouncer{}
	err := app.NewAnnounceDeck(&fakeRepo{stories: seed[:3]}, immediateTx{}, ann).Handle(t.Context())
	require.ErrorIs(t, err, domain.ErrInvalidDeck)
	assert.Empty(t, ann.ids)
}
