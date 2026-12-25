import { fireEvent, renderRouter, screen, waitFor } from 'expo-router/testing-library';

import { queryClient } from '@/api/query-client';
import { persistSession } from '@/api/session';
import Apartment from '@/app/apartments/[apartmentId]';
import Calendar from '@/app/apartments/[apartmentId]/calendar';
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
  'apartments/[apartmentId]/meters/[meterId]': MeterReading,
  'sign-in': SignIn,
  verify: Verify,
  'stories/index': Stories,
  'stories/[storyId]': Story,
  '+not-found': NotFound,
};

const apartmentId = '11111111-1111-4111-8111-111111111111';
const userId = '22222222-2222-4222-8222-222222222222';
const kitchenId = '33333333-3333-4333-8333-333333333333';
const bathId = '44444444-4444-4444-8444-444444444444';
const fridgeId = '55555555-5555-4555-8555-555555555555';
const washerId = '66666666-6666-4666-8666-666666666666';

type Room = { id: string; name: string };
type Appliance = { id: string; name: string; room_id: string | null };

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

function apartmentBody(rooms: Room[], appliances: Appliance[]) {
  return {
    id: apartmentId,
    role: 'tenant',
    status: 'active',
    rooms,
    appliances,
    members: [{ user_id: userId, role: 'tenant', owner: true }],
  };
}

async function renderPassport() {
  await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
  await renderRouter(routes, { initialUrl: `/apartments/${apartmentId}` });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

describe('passport rooms and appliances', () => {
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

  it('renders rooms and a bound appliance from GET apartment', async () => {
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`)) {
        return jsonResponse(200, { meters: [] });
      }
      return jsonResponse(
        200,
        apartmentBody(
          [{ id: kitchenId, name: 'Кухня' }],
          [{ id: fridgeId, name: 'Холодильник', room_id: kitchenId }],
        ),
      );
    });

    await renderPassport();

    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Паспорт квартиры' })).toBeOnTheScreen();
    });
    expect(screen.getByText('Кухня')).toBeOnTheScreen();
    expect(screen.getByText('Холодильник — Кухня')).toBeOnTheScreen();
    expect(String(fetchMock.mock.calls[0]?.[0])).toContain(`/v1/apartments/${apartmentId}`);
  });

  it('adds kitchen and a bound appliance, then shows both on the passport', async () => {
    let rooms: Room[] = [];
    let appliances: Appliance[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody(rooms, appliances));
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [] });
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/rooms`) && method === 'POST') {
        expect(JSON.parse(String(init?.body))).toEqual({ name: 'Кухня' });
        expect(new Headers(init?.headers).get('Idempotency-Key')).toBeTruthy();
        const room = { id: kitchenId, name: 'Кухня' };
        rooms = [...rooms, room];
        return jsonResponse(201, room);
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/appliances`) && method === 'POST') {
        expect(JSON.parse(String(init?.body))).toEqual({
          name: 'Холодильник',
          room_id: kitchenId,
        });
        const appliance = { id: fridgeId, name: 'Холодильник', room_id: kitchenId };
        appliances = [...appliances, appliance];
        return jsonResponse(201, appliance);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPassport();
    await waitFor(() => {
      expect(screen.getByText('Комнат пока нет.')).toBeOnTheScreen();
    });

    await fireEvent.changeText(screen.getByLabelText('Название комнаты'), 'Кухня');
    await fireEvent.press(screen.getByRole('button', { name: 'Добавить комнату' }));

    await waitFor(() => {
      expect(screen.getByText('Кухня')).toBeOnTheScreen();
    });

    await fireEvent.changeText(screen.getByLabelText('Название техники'), 'Холодильник');
    await fireEvent.press(screen.getByRole('button', { name: 'Комната: Кухня' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Добавить технику' }));

    await waitFor(() => {
      expect(screen.getByText('Холодильник — Кухня')).toBeOnTheScreen();
    });
  });

  it('renames a room and shows an appliance that sits on the apartment', async () => {
    let rooms: Room[] = [{ id: kitchenId, name: 'Кухня' }];
    const appliances: Appliance[] = [{ id: washerId, name: 'Стиральная машина', room_id: null }];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody(rooms, appliances));
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [] });
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/rooms/${kitchenId}`) && method === 'PATCH') {
        expect(JSON.parse(String(init?.body))).toEqual({ name: 'Кухня-гостиная' });
        rooms = [{ id: kitchenId, name: 'Кухня-гостиная' }];
        return jsonResponse(200, rooms[0]);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPassport();
    await waitFor(() => {
      expect(screen.getByText('Стиральная машина — без комнаты')).toBeOnTheScreen();
    });

    await fireEvent.press(screen.getByRole('button', { name: 'Переименовать: Кухня' }));
    await fireEvent.changeText(screen.getByLabelText('Новое название комнаты'), 'Кухня-гостиная');
    await fireEvent.press(screen.getByRole('button', { name: 'Сохранить название комнаты' }));

    await waitFor(() => {
      expect(screen.getByText('Кухня-гостиная')).toBeOnTheScreen();
    });
  });

  it('edits an appliance with PATCH and does not call replacement', async () => {
    const rooms: Room[] = [
      { id: kitchenId, name: 'Кухня' },
      { id: bathId, name: 'Ванная' },
    ];
    let appliances: Appliance[] = [{ id: fridgeId, name: 'Холодильник', room_id: kitchenId }];
    const replaceCalls: string[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody(rooms, appliances));
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/appliances/${fridgeId}`) &&
        method === 'PATCH'
      ) {
        expect(JSON.parse(String(init?.body))).toEqual({
          name: 'Холодильник Bosch',
          room_id: bathId,
        });
        appliances = [{ id: fridgeId, name: 'Холодильник Bosch', room_id: bathId }];
        return jsonResponse(200, appliances[0]);
      }
      if (url.includes('/replacement')) {
        replaceCalls.push(url);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPassport();
    await waitFor(() => {
      expect(screen.getByText('Холодильник — Кухня')).toBeOnTheScreen();
    });

    await fireEvent.press(screen.getByRole('button', { name: 'Изменить: Холодильник' }));
    expect(
      screen.getByText('Правка меняет название или комнату и не считается заменой.'),
    ).toBeOnTheScreen();
    await fireEvent.changeText(
      screen.getByLabelText('Новое название техники'),
      'Холодильник Bosch',
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Правка, комната: Ванная' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Сохранить правку' }));

    await waitFor(() => {
      expect(screen.getByText('Холодильник Bosch — Ванная')).toBeOnTheScreen();
    });
    expect(replaceCalls).toEqual([]);
  });

  it('replaces an appliance and keeps the same stored id', async () => {
    const rooms: Room[] = [
      { id: kitchenId, name: 'Кухня' },
      { id: bathId, name: 'Ванная' },
    ];
    let appliances: Appliance[] = [{ id: fridgeId, name: 'Холодильник', room_id: kitchenId }];
    const patchCalls: string[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody(rooms, appliances));
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/appliances/${fridgeId}/replacement`) &&
        method === 'POST'
      ) {
        expect(JSON.parse(String(init?.body))).toEqual({
          name: 'Холодильник Indesit',
          room_id: bathId,
        });
        expect(new Headers(init?.headers).get('Idempotency-Key')).toBeTruthy();
        appliances = [{ id: fridgeId, name: 'Холодильник Indesit', room_id: bathId }];
        return jsonResponse(200, appliances[0]);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/appliances/${fridgeId}`) &&
        method === 'PATCH'
      ) {
        patchCalls.push(url);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPassport();
    await waitFor(() => {
      expect(screen.getByText('Холодильник — Кухня')).toBeOnTheScreen();
    });

    await fireEvent.press(screen.getByRole('button', { name: 'Заменить: Холодильник' }));
    expect(
      screen.getByText('Замена оставляет ту же запись в паспорте и отмечает факт замены.'),
    ).toBeOnTheScreen();
    await fireEvent.changeText(screen.getByLabelText('Название замены'), 'Холодильник Indesit');
    await fireEvent.press(screen.getByRole('button', { name: 'Замена, комната: Ванная' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Подтвердить замену' }));

    await waitFor(() => {
      expect(screen.getByText('Холодильник Indesit — Ванная')).toBeOnTheScreen();
    });
    expect(patchCalls).toEqual([]);
    expect(appliances[0]?.id).toBe(fridgeId);
  });
});
