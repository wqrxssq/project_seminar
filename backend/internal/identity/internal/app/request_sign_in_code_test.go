package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

func TestRequestSignInCodeSendsAndStoresHash(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	sms := &fakeSMS{}
	uc := app.NewRequestSignInCode(store, sms, fakeHasher{}, fakeCodes{code: "123456"}, frozenClock{now: time.Unix(1_700_000_000, 0).UTC()})

	require.NoError(t, uc.Handle(t.Context(), "+79991234567"))
	require.Equal(t, []smsCall{{phone: "+79991234567", code: "123456"}}, sms.sent)

	rec, err := store.GetSignInCode(t.Context(), "+79991234567")
	require.NoError(t, err)
	assert.Equal(t, "hash:+79991234567:123456", rec.CodeHash)
	assert.False(t, rec.Consumed)
	assert.Equal(t, 1, rec.SendCount)
}

func TestRequestSignInCodeRejectsInvalidPhone(t *testing.T) {
	t.Parallel()
	uc := app.NewRequestSignInCode(newFakeStore(), &fakeSMS{}, fakeHasher{}, fakeCodes{code: "123456"}, frozenClock{now: time.Now().UTC()})

	err := uc.Handle(t.Context(), "89991234567")
	require.ErrorIs(t, err, domain.ErrInvalidPhone)
}

func TestRequestSignInCodeHonoursCooldownWithoutSending(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0).UTC()
	store := newFakeStore()
	sms := &fakeSMS{}
	clock := &mutableClock{now: now}
	uc := app.NewRequestSignInCode(store, sms, fakeHasher{}, fakeCodes{code: "123456"}, clock)

	require.NoError(t, uc.Handle(t.Context(), "+79991234567"))
	clock.now = now.Add(30 * time.Second)
	require.NoError(t, uc.Handle(t.Context(), "+79991234567"))
	assert.Len(t, sms.sent, 1)
}

func TestRequestSignInCodeHonoursSendCap(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_700_000_000, 0).UTC()
	store := newFakeStore()
	sms := &fakeSMS{}
	clock := &mutableClock{now: now}
	uc := app.NewRequestSignInCode(store, sms, fakeHasher{}, &seqCodes{}, clock)

	for range domain.SignInMaxSends {
		require.NoError(t, uc.Handle(t.Context(), "+79991234567"))
		clock.now = clock.now.Add(domain.SignInResendCooldown)
	}
	require.NoError(t, uc.Handle(t.Context(), "+79991234567"))
	assert.Len(t, sms.sent, domain.SignInMaxSends)
}

func TestRequestSignInCodeWrapsSMSError(t *testing.T) {
	t.Parallel()
	uc := app.NewRequestSignInCode(newFakeStore(), &fakeSMS{err: errors.New("sms down")}, fakeHasher{}, fakeCodes{code: "123456"}, frozenClock{now: time.Now().UTC()})

	err := uc.Handle(t.Context(), "+79991234567")
	require.Error(t, err)
	assert.ErrorContains(t, err, "send sign-in code")
}

type frozenClock struct{ now time.Time }

func (c frozenClock) Now() time.Time { return c.now }

type mutableClock struct{ now time.Time }

func (c *mutableClock) Now() time.Time { return c.now }

type fakeHasher struct{}

func (fakeHasher) Hash(phone domain.Phone, code string) string {
	return "hash:" + string(phone) + ":" + code
}

func (fakeHasher) Equal(phone domain.Phone, code, hash string) bool {
	return hash == "hash:"+string(phone)+":"+code
}

type fakeCodes struct{ code string }

func (f fakeCodes) SignInCode() (string, error) { return f.code, nil }

type seqCodes struct{ n int }

func (s *seqCodes) SignInCode() (string, error) {
	s.n++
	return "123456", nil
}

type smsCall struct {
	phone domain.Phone
	code  string
}

type fakeSMS struct {
	sent []smsCall
	err  error
}

func (f *fakeSMS) Send(_ context.Context, phone domain.Phone, code string) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, smsCall{phone: phone, code: code})
	return nil
}
