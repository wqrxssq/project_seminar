import { fireEvent, renderRouter, screen, waitFor } from 'expo-router/testing-library';

import { queryClient } from '@/api/query-client';
import { persistSession } from '@/api/session';
import Apartment from '@/app/apartments/[apartmentId]';
import Calendar from '@/app/apartments/[apartmentId]/calendar';
import Documents from '@/app/apartments/[apartmentId]/documents';
import Members from '@/app/apartments/[apartmentId]/members';
import MeterReading from '@/app/apartments/[apartmentId]/meters/[meterId]';
import Payment from '@/app/apartments/[apartmentId]/payments';
import Index from '@/app/index';
import Landlord from '@/app/landlord';
import RootLayout from '@/app/_layout';
import SignIn from '@/app/sign-in';
import Stories from '@/app/stories/index';
import Story from '@/app/stories/[storyId]';
import Verify from '@/app/verify';
import NotFound from '@/app/+not-found';
import { clearPendingPhone } from '@/features/auth/pending-phone';
import { formatMonth, localIsoDate, monthOf } from '@/features/meters/calendar';
import { useSessionStore } from '@/stores/session-store';
import '@/shared/i18n';

const routes = {
  _layout: RootLayout,
  index: Index,
  landlord: Landlord,
  'apartments/[apartmentId]': Apartment,
  'apartments/[apartmentId]/calendar': Calendar,
  'apartments/[apartmentId]/documents': Documents,
  'apartments/[apartmentId]/members': Members,
  'apartments/[apartmentId]/payments': Payment,
  'apartments/[apartmentId]/meters/[meterId]': MeterReading,
  'sign-in': SignIn,
  verify: Verify,
  'stories/index': Stories,
  'stories/[storyId]': Story,
  '+not-found': NotFound,
};

const firstId = '11111111-1111-4111-8111-111111111111';
const secondId = '22222222-2222-4222-8222-222222222222';
const tenantId = '33333333-3333-4333-8333-333333333333';
const residentId = '44444444-4444-4444-8444-444444444444';
const userId = '55555555-5555-4555-8555-555555555555';

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

function apartmentBody(id: string, role: 'tenant' | 'landlord' | 'resident') {
  return {
    id,
    role,
    status: 'active',
    rooms: [],
    appliances: [],
    members: [{ user_id: userId, role, owner: true }],
  };
}

function isLandlordBoardUrl(url: string): boolean {
  return url.includes('/v1/landlord/apartments');
}

async function renderApp(initialUrl: string) {
  await renderRouter(routes, { initialUrl });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

describe('landlord month board', () => {
  const fetchMock = jest.fn<ReturnType<typeof fetch>, Parameters<typeof fetch>>();
  const month = monthOf(localIsoDate());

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

  it('opens the board from the signed-in apartment list', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (isLandlordBoardUrl(url)) {
        return jsonResponse(200, { apartments: [] });
      }
      if (url.includes('/v1/apartments')) {
        return jsonResponse(200, { apartments: [] });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderApp('/');
    await waitFor(() => {
      expect(screen.getByRole('link', { name: 'Учёт квартир' })).toBeOnTheScreen();
    });

    await fireEvent.press(screen.getByRole('link', { name: 'Учёт квартир' }));

    await waitFor(() => {
      expect(screen.getByText('В учёте пока нет квартир.')).toBeOnTheScreen();
    });
    expect(screen.getByRole('header', { name: 'Учёт квартир' })).toBeOnTheScreen();
  });

  it('shows two landlord apartments with different month flags and a resident row', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (isLandlordBoardUrl(url)) {
        expect(url).toContain(`month=${month}`);
        expect(url).not.toMatch(/\/v1\/landlord\/apartments$/);
        return jsonResponse(200, {
          apartments: [
            {
              apartment_id: firstId,
              role: 'landlord',
              month,
              readings_complete: true,
              payment_confirmed: true,
            },
            {
              apartment_id: secondId,
              role: 'landlord',
              month,
              readings_complete: false,
              payment_confirmed: false,
            },
            {
              apartment_id: residentId,
              role: 'resident',
              month,
              readings_complete: true,
              payment_confirmed: false,
            },
          ],
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderApp('/landlord');

    await waitFor(() => {
      expect(
        screen.getByRole('button', {
          name: `Открыть паспорт: Арендодатель, квартира ${firstId}`,
        }),
      ).toBeOnTheScreen();
    });
    expect(screen.getByRole('header', { name: 'Учёт квартир' })).toBeOnTheScreen();
    expect(screen.getByText(`Месяц: ${formatMonth(month)}`)).toBeOnTheScreen();
    expect(
      screen.getByRole('button', {
        name: `Открыть паспорт: Арендодатель, квартира ${firstId}`,
      }),
    ).toBeOnTheScreen();
    expect(
      screen.getByRole('button', {
        name: `Открыть паспорт: Арендодатель, квартира ${secondId}`,
      }),
    ).toBeOnTheScreen();
    expect(
      screen.getByRole('button', {
        name: `Открыть паспорт: Живу сам, квартира ${residentId}`,
      }),
    ).toBeOnTheScreen();
    expect(screen.getByText(`Квартира ${firstId}`)).toBeOnTheScreen();
    expect(screen.getByText(`Квартира ${secondId}`)).toBeOnTheScreen();
    expect(screen.getByText(`Квартира ${residentId}`)).toBeOnTheScreen();
    expect(screen.queryByText(`Квартира ${tenantId}`)).not.toBeOnTheScreen();
    expect(screen.getAllByText('Показания сданы')).toHaveLength(2);
    expect(screen.getByText('Показания не сданы')).toBeOnTheScreen();
    expect(screen.getByText('Платёж закрыт')).toBeOnTheScreen();
    expect(screen.getAllByText('Платёж открыт')).toHaveLength(2);
    expect(screen.getByText('Живу сам')).toBeOnTheScreen();
  });

  it('opens the apartment passport from a board row', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (isLandlordBoardUrl(url)) {
        return jsonResponse(200, {
          apartments: [
            {
              apartment_id: firstId,
              role: 'landlord',
              month,
              readings_complete: true,
              payment_confirmed: false,
            },
          ],
        });
      }
      if (url.endsWith(`/v1/apartments/${firstId}/meters`)) {
        return jsonResponse(200, { meters: [] });
      }
      if (url.endsWith(`/v1/apartments/${firstId}`)) {
        return jsonResponse(200, apartmentBody(firstId, 'landlord'));
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderApp('/landlord');
    await waitFor(() => {
      expect(
        screen.getByRole('button', {
          name: `Открыть паспорт: Арендодатель, квартира ${firstId}`,
        }),
      ).toBeOnTheScreen();
    });

    await fireEvent.press(
      screen.getByRole('button', {
        name: `Открыть паспорт: Арендодатель, квартира ${firstId}`,
      }),
    );

    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Паспорт квартиры' })).toBeOnTheScreen();
    });
    expect(screen.getByText('Арендодатель')).toBeOnTheScreen();
  });

  it('shows an empty board when the caller has only tenant apartments', async () => {
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (isLandlordBoardUrl(url)) {
        expect(url).toContain(`month=${month}`);
        return jsonResponse(200, { apartments: [] });
      }
      if (url.includes('/v1/apartments')) {
        return jsonResponse(200, {
          apartments: [apartmentBody(tenantId, 'tenant')],
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderApp('/landlord');

    await waitFor(() => {
      expect(screen.getByText('В учёте пока нет квартир.')).toBeOnTheScreen();
    });
    expect(screen.queryByText('Наниматель')).not.toBeOnTheScreen();
    expect(screen.queryByText(`Квартира ${tenantId}`)).not.toBeOnTheScreen();
  });

  it('sends an unsigned user from the landlord board to sign-in', async () => {
    await renderApp('/landlord');

    expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    expect(screen.queryByRole('header', { name: 'Учёт квартир' })).not.toBeOnTheScreen();
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
