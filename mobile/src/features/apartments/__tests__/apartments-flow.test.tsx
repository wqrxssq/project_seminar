import { fireEvent, renderRouter, screen, waitFor } from 'expo-router/testing-library';

import { queryClient } from '@/api/query-client';
import { persistSession } from '@/api/session';
import Apartment from '@/app/apartments/[apartmentId]';
import Calendar from '@/app/apartments/[apartmentId]/calendar';
import Documents from '@/app/apartments/[apartmentId]/documents';
import MeterReading from '@/app/apartments/[apartmentId]/meters/[meterId]';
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
  'apartments/[apartmentId]/calendar': Calendar,
  'apartments/[apartmentId]/documents': Documents,
  'apartments/[apartmentId]/meters/[meterId]': MeterReading,
  'sign-in': SignIn,
  verify: Verify,
  'stories/index': Stories,
  'stories/[storyId]': Story,
  '+not-found': NotFound,
};

const apartmentId = '11111111-1111-4111-8111-111111111111';
const userId = '22222222-2222-4222-8222-222222222222';

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

function apartment(role: 'tenant' | 'landlord' | 'resident') {
  return {
    id: apartmentId,
    role,
    status: 'active',
    rooms: [],
    appliances: [],
    members: [{ user_id: userId, role, owner: true }],
  };
}

async function renderApp(initialUrl = '/') {
  await renderRouter(routes, { initialUrl });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

describe('apartments flow', () => {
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

  it('shows an empty apartment list after sign-in', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
    fetchMock.mockImplementation(async () => jsonResponse(200, { apartments: [] }));

    await renderApp();

    await waitFor(() => {
      expect(screen.getByText('Пока нет квартир. Создайте паспорт своей ролью.')).toBeOnTheScreen();
    });
    expect(screen.getByRole('header', { name: 'Квартиры' })).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Я наниматель' })).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Я арендодатель' })).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Живу сам' })).toBeOnTheScreen();
    expect(screen.getByRole('link', { name: 'Сторис' })).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Выйти' })).toBeOnTheScreen();
    expect(String(fetchMock.mock.calls[0]?.[0])).toContain('/v1/apartments');
  });

  it.each([
    ['Я наниматель', 'tenant', 'Наниматель', 'Вы owner стороны нанимателя.'],
    [
      'Я арендодатель',
      'landlord',
      'Арендодатель',
      'Вы owner стороны арендодателя. Стороны нанимателя нет.',
    ],
    ['Живу сам', 'resident', 'Живу сам', 'Вы owner единственной стороны. Стороны нанимателя нет.'],
  ] as const)(
    'creates an apartment as %s and opens the empty passport',
    async (button, role, roleLabel, ownerText) => {
      await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
      let created = false;
      fetchMock.mockImplementation(async (input, init) => {
        const url = String(input);
        const method = (init?.method ?? 'GET').toUpperCase();
        if (url.endsWith('/v1/apartments') && method === 'POST') {
          created = true;
          expect(JSON.parse(String(init?.body))).toEqual({ role });
          expect(new Headers(init?.headers).get('Idempotency-Key')).toBeTruthy();
          return jsonResponse(201, apartment(role));
        }
        if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
          return jsonResponse(200, { meters: [] });
        }
        if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
          return jsonResponse(200, apartment(role));
        }
        if (url.endsWith('/v1/apartments')) {
          return jsonResponse(200, { apartments: created ? [apartment(role)] : [] });
        }
        return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
      });

      await renderApp();
      await waitFor(() => {
        expect(screen.getByRole('button', { name: button })).toBeOnTheScreen();
      });

      await fireEvent.press(screen.getByRole('button', { name: button }));

      await waitFor(() => {
        expect(screen.getByRole('header', { name: 'Паспорт квартиры' })).toBeOnTheScreen();
      });
      expect(screen.getByText(roleLabel)).toBeOnTheScreen();
      expect(screen.getByText(ownerText)).toBeOnTheScreen();
      expect(screen.getByText('Комнат пока нет.')).toBeOnTheScreen();
      expect(screen.getByText('Техники пока нет.')).toBeOnTheScreen();
      await waitFor(() => {
        expect(screen.getByText('Счётчиков пока нет.')).toBeOnTheScreen();
      });
      expect(screen.getByRole('button', { name: 'Добавить комнату' })).toBeOnTheScreen();

      await fireEvent.press(screen.getByRole('link', { name: 'К списку квартир' }));

      await waitFor(() => {
        expect(
          screen.getByRole('button', { name: `Открыть квартиру: ${roleLabel}` }),
        ).toBeOnTheScreen();
      });
    },
  );

  it('shows a russian apartment_limit message without a paywall', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith('/v1/apartments') && method === 'POST') {
        return jsonResponse(403, {
          error: { code: 'apartment_limit', message: 'apartment limit reached' },
        });
      }
      if (url.endsWith('/v1/apartments')) {
        return jsonResponse(200, { apartments: [apartment('tenant')] });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderApp();
    await waitFor(() => {
      expect(
        screen.getByRole('button', { name: 'Открыть квартиру: Наниматель' }),
      ).toBeOnTheScreen();
    });

    await fireEvent.press(screen.getByRole('button', { name: 'Я наниматель' }));

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(
        'На базовом тарифе можно вести одну квартиру.',
      );
    });
    expect(screen.queryByText('Premium')).not.toBeOnTheScreen();
    expect(screen.getByRole('header', { name: 'Квартиры' })).toBeOnTheScreen();
  });

  it('sends an unsigned user from the apartment list to sign-in', async () => {
    await renderApp('/');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Квартиры' })).not.toBeOnTheScreen();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('sends an unsigned user from an apartment passport to sign-in', async () => {
    await renderApp(`/apartments/${apartmentId}`);

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Паспорт квартиры' })).not.toBeOnTheScreen();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('sends an unsigned user from a calendar screen to sign-in', async () => {
    await renderApp(`/apartments/${apartmentId}/calendar`);

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Календарь' })).not.toBeOnTheScreen();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('sends an unsigned user from a documents screen to sign-in', async () => {
    await renderApp(`/apartments/${apartmentId}/documents`);

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Документы' })).not.toBeOnTheScreen();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('sends an unsigned user from a meter reading screen to sign-in', async () => {
    await renderApp(`/apartments/${apartmentId}/meters/77777777-7777-4777-8777-777777777777`);

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Сдать показание' })).not.toBeOnTheScreen();
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
