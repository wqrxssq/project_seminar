import { fireEvent, renderRouter, screen, waitFor } from 'expo-router/testing-library';

import { queryClient } from '@/api/query-client';
import { persistSession } from '@/api/session';
import { getAccessToken, getRefreshToken } from '@/api/token-storage';
import Apartment from '@/app/apartments/[apartmentId]';
import Index from '@/app/index';
import RootLayout from '@/app/_layout';
import SignIn from '@/app/sign-in';
import Stories from '@/app/stories/index';
import Story from '@/app/stories/[storyId]';
import Verify from '@/app/verify';
import NotFound from '@/app/+not-found';
import { deviceTimezone } from '@/features/auth/device';
import { clearPendingPhone, setPendingPhone } from '@/features/auth/pending-phone';
import { clearPendingInvite } from '@/features/invites/pending-invite';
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

describe('login flow', () => {
  const fetchMock = jest.fn<ReturnType<typeof fetch>, Parameters<typeof fetch>>();

  beforeEach(async () => {
    fetchMock.mockReset();
    globalThis.fetch = fetchMock as unknown as typeof fetch;
    queryClient.clear();
    clearPendingPhone();
    clearPendingInvite();
    useSessionStore.getState().setStatus('unknown');
  });

  it('requests a sign-in code for a valid phone', async () => {
    fetchMock.mockResolvedValueOnce(new Response(null, { status: 202 }));

    await renderApp();
    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();

    await fireEvent.changeText(screen.getByLabelText('Номер телефона'), '+79991234567');
    await fireEvent.press(screen.getByRole('button', { name: 'Получить код' }));

    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Код из SMS' })).toBeOnTheScreen();
    });
    expect(String(fetchMock.mock.calls[0]?.[0])).toContain('/v1/auth/codes');
    expect(JSON.parse(String(fetchMock.mock.calls[0]?.[1]?.body))).toEqual({
      phone: '+79991234567',
    });
  });

  it('shows a russian error when the code is wrong', async () => {
    setPendingPhone('+79991234567');
    fetchMock.mockResolvedValueOnce(
      jsonResponse(401, { error: { code: 'unauthorized', message: 'invalid sign-in code' } }),
    );

    await renderApp('/verify');
    expect(screen.getByRole('header', { name: 'Код из SMS' })).toBeOnTheScreen();

    await fireEvent.changeText(screen.getByLabelText('Код'), '000000');
    await fireEvent.press(screen.getByRole('button', { name: 'Войти' }));

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(
        'Неверный код. Проверьте SMS и попробуйте ещё раз.',
      );
    });
    expect(useSessionStore.getState().status).toBe('signedOut');
    await expect(getAccessToken()).resolves.toBeNull();
  });

  it('persists the session and registers the device timezone after a valid code', async () => {
    setPendingPhone('+79991234567');
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url.includes('/v1/auth/sessions') && !url.includes('/refresh')) {
        return jsonResponse(200, {
          access_token: 'access-1',
          refresh_token: 'refresh-1',
          expires_in: 900,
        });
      }
      if (url.includes('/v1/me/devices')) {
        return new Response(null, { status: 204 });
      }
      if (url.includes('/v1/apartments')) {
        return jsonResponse(200, { apartments: [] });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderApp('/verify');
    await fireEvent.changeText(screen.getByLabelText('Код'), '123456');
    await fireEvent.press(screen.getByRole('button', { name: 'Войти' }));

    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Квартирник' })).toBeOnTheScreen();
    });
    expect(screen.getByText('Вы вошли')).toBeOnTheScreen();
    await expect(getAccessToken()).resolves.toBe('access-1');
    await expect(getRefreshToken()).resolves.toBe('refresh-1');
    expect(useSessionStore.getState().status).toBe('signedIn');

    const deviceCall = fetchMock.mock.calls.find((call) =>
      String(call[0]).includes('/v1/me/devices'),
    );
    expect(deviceCall).toBeDefined();
    expect(JSON.parse(String(deviceCall?.[1]?.body))).toEqual(
      expect.objectContaining({
        timezone: deviceTimezone(),
        platform: 'ios',
        push_token: 'm2-native-stub',
      }),
    );
  });

  it('clears the session on logout', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url.includes('/v1/auth/sessions/current')) {
        return new Response(null, { status: 204 });
      }
      if (url.includes('/v1/apartments')) {
        return jsonResponse(200, { apartments: [] });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderApp();
    expect(screen.getByRole('header', { name: 'Квартирник' })).toBeOnTheScreen();

    await fireEvent.press(screen.getByRole('button', { name: 'Выйти' }));

    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    });
    await expect(getAccessToken()).resolves.toBeNull();
    await expect(getRefreshToken()).resolves.toBeNull();
    expect(useSessionStore.getState().status).toBe('signedOut');
    expect(
      fetchMock.mock.calls.some((call) => String(call[0]).includes('/v1/auth/sessions/current')),
    ).toBe(true);
  });
});
