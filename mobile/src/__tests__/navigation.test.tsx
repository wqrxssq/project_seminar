import { fireEvent, renderRouter, screen, waitFor } from 'expo-router/testing-library';

import RootLayout from '@/app/_layout';
import Index from '@/app/index';
import NotFound from '@/app/+not-found';
import SignIn from '@/app/sign-in';
import Stories from '@/app/stories/index';
import Story from '@/app/stories/[storyId]';
import Verify from '@/app/verify';
import { persistSession } from '@/api/session';
import { queryClient } from '@/api/query-client';
import { clearPendingPhone } from '@/features/auth/pending-phone';
import { useSessionStore } from '@/stores/session-store';

const routes = {
  _layout: RootLayout,
  index: Index,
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
    useSessionStore.getState().setStatus('unknown');
  });

  it('opens the sign-in screen when signed out', async () => {
    await renderApp('/');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
  });

  it('opens the signed-in home when a session exists', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });

    await renderApp('/');

    expect(screen).toHavePathname('/');
    expect(screen.getByRole('header', { name: 'Квартирник' })).toBeOnTheScreen();
  });

  it('keeps unsigned users off the stories list', async () => {
    await renderApp('/stories');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Сторис' })).not.toBeOnTheScreen();
  });

  it('leads from an unknown path back home', async () => {
    await renderApp('/nope');

    expect(screen.getByRole('header', { name: 'Такой страницы нет' })).toBeOnTheScreen();

    await fireEvent.press(screen.getByRole('link', { name: 'На главную' }));

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
  });
});
