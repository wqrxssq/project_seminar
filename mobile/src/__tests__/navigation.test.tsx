import { fireEvent, renderRouter, screen, waitFor } from 'expo-router/testing-library';

import RootLayout from '@/app/_layout';
import Apartment from '@/app/apartments/[apartmentId]';
import Calendar from '@/app/apartments/[apartmentId]/calendar';
import Payment from '@/app/apartments/[apartmentId]/payments';
import Documents from '@/app/apartments/[apartmentId]/documents';
import Members from '@/app/apartments/[apartmentId]/members';
import MeterReading from '@/app/apartments/[apartmentId]/meters/[meterId]';
import Invite from '@/app/invites/[code]';
import Index from '@/app/index';
import Landlord from '@/app/landlord';
import NotFound from '@/app/+not-found';
import SignIn from '@/app/sign-in';
import Stories from '@/app/stories/index';
import Story from '@/app/stories/[storyId]';
import Verify from '@/app/verify';
import { persistSession } from '@/api/session';
import { queryClient } from '@/api/query-client';
import { clearPendingPhone } from '@/features/auth/pending-phone';
import { clearPendingInvite } from '@/features/invites/pending-invite';
import { useSessionStore } from '@/stores/session-store';

const routes = {
  _layout: RootLayout,
  index: Index,
  'apartments/[apartmentId]': Apartment,
  'apartments/[apartmentId]/calendar': Calendar,
  'apartments/[apartmentId]/payments': Payment,
  'apartments/[apartmentId]/documents': Documents,
  'apartments/[apartmentId]/members': Members,
  'apartments/[apartmentId]/meters/[meterId]': MeterReading,
  landlord: Landlord,
  'invites/[code]': Invite,
  'sign-in': SignIn,
  verify: Verify,
  'stories/index': Stories,
  'stories/[storyId]': Story,
  '+not-found': NotFound,
};

async function renderApp(initialUrl: string) {
  await renderRouter(routes, { initialUrl });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

describe('navigation', () => {
  beforeEach(() => {
    queryClient.clear();
    clearPendingPhone();
    clearPendingInvite();
    useSessionStore.getState().setStatus('unknown');
  });

  it('opens the sign-in screen when signed out', async () => {
    await renderApp('/');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
  });

  it('opens the signed-in home when a session exists', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
    globalThis.fetch = jest.fn(async () => {
      return new Response(JSON.stringify({ apartments: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      });
    }) as unknown as typeof fetch;

    await renderApp('/');

    expect(screen).toHavePathname('/');
    expect(screen.getByRole('header', { name: 'Квартирник' })).toBeOnTheScreen();
    expect(screen.getByRole('header', { name: 'Квартиры' })).toBeOnTheScreen();
  });

  it('keeps unsigned users off the stories list', async () => {
    await renderApp('/stories');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Сторис' })).not.toBeOnTheScreen();
  });

  it('keeps unsigned users off an apartment passport', async () => {
    await renderApp('/apartments/11111111-1111-4111-8111-111111111111');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Паспорт квартиры' })).not.toBeOnTheScreen();
  });

  it('keeps unsigned users off a calendar screen', async () => {
    await renderApp('/apartments/11111111-1111-4111-8111-111111111111/calendar');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Календарь' })).not.toBeOnTheScreen();
  });

  it('keeps unsigned users off a payment screen', async () => {
    await renderApp('/apartments/11111111-1111-4111-8111-111111111111/payments');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Платёж' })).not.toBeOnTheScreen();
  });

  it('keeps unsigned users off a documents screen', async () => {
    await renderApp('/apartments/11111111-1111-4111-8111-111111111111/documents');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Документы' })).not.toBeOnTheScreen();
  });

  it('keeps unsigned users off a members screen', async () => {
    await renderApp('/apartments/11111111-1111-4111-8111-111111111111/members');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Участники и приглашения' })).not.toBeOnTheScreen();
  });

  it('keeps unsigned users off the landlord board', async () => {
    await renderApp('/landlord');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Учёт квартир' })).not.toBeOnTheScreen();
  });

  it('sends unsigned users from an invite link to sign-in', async () => {
    await renderApp('/invites/invite-code-1');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Приглашение' })).not.toBeOnTheScreen();
  });

  it('keeps unsigned users off a meter reading screen', async () => {
    await renderApp(
      '/apartments/11111111-1111-4111-8111-111111111111/meters/77777777-7777-4777-8777-777777777777',
    );

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Показание' })).not.toBeOnTheScreen();
  });

  it('leads from an unknown path back home', async () => {
    await renderApp('/nope');

    expect(screen.getByRole('header', { name: 'Такой страницы нет' })).toBeOnTheScreen();

    await fireEvent.press(screen.getByRole('link', { name: 'На главную' }));

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
  });
});
