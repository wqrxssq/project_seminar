import { fireEvent, renderRouter, screen, waitFor } from 'expo-router/testing-library';

import { queryClient } from '@/api/query-client';
import { persistSession } from '@/api/session';
import Apartment from '@/app/apartments/[apartmentId]';
import Index from '@/app/index';
import RootLayout from '@/app/_layout';
import SignIn from '@/app/sign-in';
import Stories from '@/app/stories/index';
import Story from '@/app/stories/[storyId]';
import Verify from '@/app/verify';
import NotFound from '@/app/+not-found';
import { clearPendingPhone } from '@/features/auth/pending-phone';
import { useSessionStore } from '@/stores/session-store';
import '@/shared/i18n';

const routes = {
  _layout: RootLayout,
  index: Index,
  'apartments/[apartmentId]': Apartment,
  'sign-in': SignIn,
  verify: Verify,
  'stories/index': Stories,
  'stories/[storyId]': Story,
  '+not-found': NotFound,
};

const stories = [
  {
    id: 'utilities',
    title: 'Что входит в ЖКХ',
    body: 'Текст ЖКХ из API.',
  },
  {
    id: 'electricity_modes',
    title: 'Режимы счётчика электричества',
    body: 'Текст про режимы счётчика из API.',
  },
  {
    id: 'insurance',
    title: 'Страховка',
    body: 'Текст про страховку из API.',
  },
  {
    id: 'registration',
    title: 'Регистрация в квартире',
    body: 'Текст про регистрацию из API.',
  },
] as const;

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

async function renderApp(initialUrl = '/') {
  await renderRouter(routes, { initialUrl });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

describe('stories flow', () => {
  const fetchMock = jest.fn<ReturnType<typeof fetch>, Parameters<typeof fetch>>();

  beforeEach(async () => {
    fetchMock.mockReset();
    globalThis.fetch = fetchMock as unknown as typeof fetch;
    queryClient.clear();
    queryClient.setDefaultOptions({ queries: { retry: false } });
    clearPendingPhone();
    useSessionStore.getState().setStatus('unknown');
  });

  afterEach(() => {
    queryClient.setDefaultOptions({ queries: { retry: 1 } });
  });

  it('lists exactly four story titles from the api', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url.includes('/v1/stories')) {
        return jsonResponse(200, { stories });
      }
      return jsonResponse(200, { apartments: [] });
    });

    await renderApp();
    await fireEvent.press(screen.getByRole('link', { name: 'Сторис' }));

    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Что входит в ЖКХ' })).toBeOnTheScreen();
    });
    expect(screen.getByRole('header', { name: 'Сторис' })).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Режимы счётчика электричества' })).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Страховка' })).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Регистрация в квартире' })).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Налоги' })).not.toBeOnTheScreen();
    expect(fetchMock.mock.calls.some((call) => String(call[0]).includes('/v1/stories'))).toBe(true);
  });

  it('opens a card and shows read-only api text', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url.includes('/v1/stories/utilities')) {
        return jsonResponse(200, stories[0]);
      }
      if (url.includes('/v1/stories')) {
        return jsonResponse(200, { stories });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderApp('/stories');
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Что входит в ЖКХ' })).toBeOnTheScreen();
    });

    await fireEvent.press(screen.getByRole('button', { name: 'Что входит в ЖКХ' }));

    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Что входит в ЖКХ' })).toBeOnTheScreen();
    });
    expect(screen.getByText('Текст ЖКХ из API.')).toBeOnTheScreen();
    expect(screen.queryByLabelText('Текст ЖКХ из API.')).not.toBeOnTheScreen();
    expect(screen.queryByDisplayValue('Текст ЖКХ из API.')).not.toBeOnTheScreen();
  });

  it('shows a russian error when the list request fails', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
    fetchMock.mockImplementation(async () =>
      jsonResponse(500, { error: { code: 'internal', message: 'boom' } }),
    );

    await renderApp('/stories');

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(
        'Не получилось загрузить сторис. Попробуйте ещё раз.',
      );
    });
    expect(screen.getByRole('button', { name: 'Повторить' })).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Что входит в ЖКХ' })).not.toBeOnTheScreen();
  });

  it('shows a russian error when stories stay unauthorized after refresh', async () => {
    await persistSession({ accessToken: 'expired-access', refreshToken: 'refresh-1' });
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url.includes('/v1/auth/sessions/refresh')) {
        return jsonResponse(200, {
          access_token: 'fresh-access',
          refresh_token: 'refresh-2',
          expires_in: 900,
        });
      }
      return jsonResponse(401, { error: { code: 'unauthorized', message: 'no' } });
    });

    await renderApp('/stories');

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(
        'Не получилось загрузить сторис. Попробуйте ещё раз.',
      );
    });
    expect(screen.queryByRole('button', { name: 'Что входит в ЖКХ' })).not.toBeOnTheScreen();
  });

  it('sends an unsigned user from stories to sign-in', async () => {
    await renderApp('/stories');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Сторис' })).not.toBeOnTheScreen();
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
