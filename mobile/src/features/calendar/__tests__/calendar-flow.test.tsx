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
import { formatMonth, formatReadOn, localIsoDate, monthOf } from '@/features/meters/calendar';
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
const landlordId = '33333333-3333-4333-8333-333333333333';
const electricityId = 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa';
const coldId = 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb';
const electricityTaskId = 'c1111111-1111-4111-8111-111111111111';
const coldTaskId = 'c2222222-2222-4222-8222-222222222222';
const paymentTaskId = 'c3333333-3333-4333-8333-333333333333';
const maintenanceTaskId = 'c4444444-4444-4444-8444-444444444444';

type Task = {
  id: string;
  kind: 'reading' | 'payment' | 'maintenance';
  status: 'open' | 'closed';
  month?: string;
  due_on?: string;
  meter_id?: string | null;
  title?: string;
};

type Reading = {
  meter_id: string;
  month: string;
  value: number;
  read_on: string;
  status: 'committed' | 'awaiting_upload';
  photo_object_id: string | null;
};

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

function lastDayOf(month: string): string {
  const year = Number(month.slice(0, 4));
  const monthIndex = Number(month.slice(5, 7));
  const day = new Date(year, monthIndex, 0).getDate();
  return `${month}-${String(day).padStart(2, '0')}`;
}

function apartmentBody(
  role: 'tenant' | 'landlord' | 'resident',
  members: { user_id: string; role: 'tenant' | 'landlord' | 'resident'; owner: boolean }[],
) {
  return {
    id: apartmentId,
    role,
    status: 'active',
    rooms: [],
    appliances: [],
    members,
  };
}

function readingTask(id: string, meterId: string, status: 'open' | 'closed', month: string): Task {
  return {
    id,
    kind: 'reading',
    status,
    month,
    due_on: lastDayOf(month),
    meter_id: meterId,
  };
}

function paymentTask(status: 'open' | 'closed', month: string): Task {
  return {
    id: paymentTaskId,
    kind: 'payment',
    status,
    month,
    due_on: lastDayOf(month),
  };
}

function isTasksUrl(url: string): boolean {
  return url.includes(`/v1/apartments/${apartmentId}/tasks`) && !url.includes('/completion');
}

async function renderCalendar() {
  await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
  await renderRouter(routes, { initialUrl: `/apartments/${apartmentId}/calendar` });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

describe('calendar and maintenance', () => {
  const fetchMock = jest.fn<ReturnType<typeof fetch>, Parameters<typeof fetch>>();
  const today = localIsoDate();
  const month = monthOf(today);
  const monthDue = lastDayOf(month);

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

  it('shows two open reading tasks when two meters have no readings', async () => {
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`)) {
        return jsonResponse(200, {
          meters: [
            { id: electricityId, kind: 'electricity' },
            { id: coldId, kind: 'cold_water' },
          ],
        });
      }
      if (isTasksUrl(url)) {
        expect(url).toContain(`month=${month}`);
        return jsonResponse(200, {
          tasks: [
            readingTask(electricityTaskId, electricityId, 'open', month),
            readingTask(coldTaskId, coldId, 'open', month),
            paymentTask('open', month),
          ],
        });
      }
      return jsonResponse(
        200,
        apartmentBody('resident', [{ user_id: userId, role: 'resident', owner: true }]),
      );
    });

    await renderCalendar();

    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Календарь' })).toBeOnTheScreen();
    });
    expect(screen.getByText(`Месяц: ${formatMonth(month)}`)).toBeOnTheScreen();
    expect(
      screen.getByText(`Показания: Электричество, открыта, срок ${formatReadOn(monthDue)}`),
    ).toBeOnTheScreen();
    expect(
      screen.getByText(`Показания: Холодная вода, открыта, срок ${formatReadOn(monthDue)}`),
    ).toBeOnTheScreen();
    expect(screen.getByRole('link', { name: 'Открыть счётчик: Электричество' })).toBeOnTheScreen();
    expect(screen.getByRole('link', { name: 'Открыть счётчик: Холодная вода' })).toBeOnTheScreen();
  });

  it('closes only the submitted meter reading task after returning to the calendar', async () => {
    let readings: Reading[] = [];
    let electricityStatus: 'open' | 'closed' = 'open';
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('resident', [{ user_id: userId, role: 'resident', owner: true }]),
        );
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, {
          meters: [
            { id: electricityId, kind: 'electricity' },
            { id: coldId, kind: 'cold_water' },
          ],
        });
      }
      if (isTasksUrl(url) && method === 'GET') {
        return jsonResponse(200, {
          tasks: [
            readingTask(electricityTaskId, electricityId, electricityStatus, month),
            readingTask(coldTaskId, coldId, 'open', month),
            paymentTask('open', month),
          ],
        });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings`) &&
        method === 'GET'
      ) {
        return jsonResponse(200, { readings });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'GET'
      ) {
        const current = readings.find((reading) => reading.month === month);
        if (!current) {
          return jsonResponse(404, { error: { code: 'not_found', message: 'reading not found' } });
        }
        return jsonResponse(200, current);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'PUT'
      ) {
        const body = JSON.parse(String(init?.body)) as { value: number; read_on: string };
        const reading: Reading = {
          meter_id: electricityId,
          month,
          value: body.value,
          read_on: body.read_on,
          status: 'committed',
          photo_object_id: null,
        };
        readings = [reading];
        electricityStatus = 'closed';
        return jsonResponse(200, { reading });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderCalendar();
    await waitFor(() => {
      expect(
        screen.getByText(`Показания: Электричество, открыта, срок ${formatReadOn(monthDue)}`),
      ).toBeOnTheScreen();
    });

    await fireEvent.press(screen.getByRole('link', { name: 'Открыть счётчик: Электричество' }));
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Сдать показание' })).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Показание'), '120');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));
    await waitFor(() => {
      expect(
        screen.getByText(`Текущее показание: 120, дата ${formatReadOn(today)}`),
      ).toBeOnTheScreen();
    });

    await fireEvent.press(screen.getByRole('link', { name: 'К паспорту' }));
    await waitFor(() => {
      expect(screen.getByRole('link', { name: 'Календарь' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('link', { name: 'Календарь' }));
    await waitFor(() => {
      expect(
        screen.getByText(`Показания: Электричество, закрыта, срок ${formatReadOn(monthDue)}`),
      ).toBeOnTheScreen();
    });
    expect(
      screen.getByText(`Показания: Холодная вода, открыта, срок ${formatReadOn(monthDue)}`),
    ).toBeOnTheScreen();
    expect(screen.getByText(`Платёж, открыта, срок ${formatReadOn(monthDue)}`)).toBeOnTheScreen();
  });

  it.each([
    ['resident', [{ user_id: userId, role: 'resident' as const, owner: true }]],
    [
      'tenant',
      [
        { user_id: landlordId, role: 'landlord' as const, owner: true },
        { user_id: userId, role: 'tenant' as const, owner: true },
      ],
    ],
  ] as const)(
    'keeps the payment task open for %s until the month is closed',
    async (role, members) => {
      fetchMock.mockImplementation(async (input) => {
        const url = String(input);
        if (url.endsWith(`/v1/apartments/${apartmentId}/meters`)) {
          return jsonResponse(200, { meters: [] });
        }
        if (isTasksUrl(url)) {
          return jsonResponse(200, { tasks: [paymentTask('open', month)] });
        }
        return jsonResponse(200, apartmentBody(role, [...members]));
      });

      await renderCalendar();
      await waitFor(() => {
        expect(
          screen.getByText(`Платёж, открыта, срок ${formatReadOn(monthDue)}`),
        ).toBeOnTheScreen();
      });
      expect(
        screen.getByText(
          'Задача закрывается после подтверждения арендодателя или взноса единственной стороны.',
        ),
      ).toBeOnTheScreen();
    },
  );

  it('adds a maintenance task with a due date and shows it on that date', async () => {
    const dueOn = `${month}-15`;
    let tasks: Task[] = [paymentTask('open', month)];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('resident', [{ user_id: userId, role: 'resident', owner: true }]),
        );
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [] });
      }
      if (isTasksUrl(url) && method === 'GET') {
        return jsonResponse(200, { tasks });
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/tasks`) && method === 'POST') {
        expect(JSON.parse(String(init?.body))).toEqual({ title: 'чистка бойлера', due_on: dueOn });
        expect(new Headers(init?.headers).get('Idempotency-Key')).toBeTruthy();
        const created: Task = {
          id: maintenanceTaskId,
          kind: 'maintenance',
          status: 'open',
          month,
          due_on: dueOn,
          title: 'чистка бойлера',
        };
        tasks = [...tasks, created];
        return jsonResponse(201, created);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderCalendar();
    await waitFor(() => {
      expect(
        screen.getByRole('button', { name: 'Добавить задачу обслуживания' }),
      ).toBeOnTheScreen();
    });

    await fireEvent.changeText(screen.getByLabelText('Название обслуживания'), 'чистка бойлера');
    await fireEvent.changeText(screen.getByLabelText('Дата срока'), dueOn);
    await fireEvent.press(screen.getByRole('button', { name: 'Добавить задачу обслуживания' }));

    await waitFor(() => {
      expect(
        screen.getByText(`чистка бойлера, открыта, срок ${formatReadOn(dueOn)}`),
      ).toBeOnTheScreen();
    });
  });

  it('completes an open maintenance task', async () => {
    const dueOn = `${month}-15`;
    let tasks: Task[] = [
      paymentTask('open', month),
      {
        id: maintenanceTaskId,
        kind: 'maintenance',
        status: 'open',
        month,
        due_on: dueOn,
        title: 'чистка бойлера',
      },
    ];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('resident', [{ user_id: userId, role: 'resident', owner: true }]),
        );
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [] });
      }
      if (isTasksUrl(url) && method === 'GET') {
        return jsonResponse(200, { tasks });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/tasks/${maintenanceTaskId}/completion`) &&
        method === 'POST'
      ) {
        expect(new Headers(init?.headers).get('Idempotency-Key')).toBeTruthy();
        const closed: Task = {
          id: maintenanceTaskId,
          kind: 'maintenance',
          status: 'closed',
          month,
          due_on: dueOn,
          title: 'чистка бойлера',
        };
        tasks = [paymentTask('open', month), closed];
        return jsonResponse(200, closed);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderCalendar();
    await waitFor(() => {
      expect(
        screen.getByRole('button', { name: 'Отметить выполненным: чистка бойлера' }),
      ).toBeOnTheScreen();
    });

    await fireEvent.press(
      screen.getByRole('button', { name: 'Отметить выполненным: чистка бойлера' }),
    );

    await waitFor(() => {
      expect(
        screen.getByText(`чистка бойлера, закрыта, срок ${formatReadOn(dueOn)}`),
      ).toBeOnTheScreen();
    });
    expect(
      screen.queryByRole('button', { name: 'Отметить выполненным: чистка бойлера' }),
    ).not.toBeOnTheScreen();
  });

  it('shows the same maintenance task the other side would read from GET', async () => {
    const dueOn = `${month}-15`;
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`)) {
        return jsonResponse(200, { meters: [] });
      }
      if (isTasksUrl(url)) {
        return jsonResponse(200, {
          tasks: [
            paymentTask('open', month),
            {
              id: maintenanceTaskId,
              kind: 'maintenance',
              status: 'open',
              month,
              due_on: dueOn,
              title: 'чистка бойлера',
            },
          ],
        });
      }
      return jsonResponse(
        200,
        apartmentBody('landlord', [
          { user_id: userId, role: 'landlord', owner: true },
          { user_id: landlordId, role: 'tenant', owner: true },
        ]),
      );
    });

    await renderCalendar();
    await waitFor(() => {
      expect(
        screen.getByText(`чистка бойлера, открыта, срок ${formatReadOn(dueOn)}`),
      ).toBeOnTheScreen();
    });
  });
});
