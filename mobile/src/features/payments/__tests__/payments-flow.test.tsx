import { fireEvent, renderRouter, screen, waitFor } from 'expo-router/testing-library';

import { queryClient } from '@/api/query-client';
import { persistSession } from '@/api/session';
import Apartment from '@/app/apartments/[apartmentId]';
import Calendar from '@/app/apartments/[apartmentId]/calendar';
import Payment from '@/app/apartments/[apartmentId]/payments';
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
import { setFilePickerForTests } from '@/services/file-picker';
import { stubPdfFile, stubPngFile } from '@/services/file-picker-stub';
import { FilePickError } from '@/services/picked-file';
import { useSessionStore } from '@/stores/session-store';
import '@/shared/i18n';

const routes = {
  _layout: RootLayout,
  index: Index,
  'apartments/[apartmentId]': Apartment,
  'apartments/[apartmentId]/calendar': Calendar,
  'apartments/[apartmentId]/payments': Payment,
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
const paymentTaskId = 'c3333333-3333-4333-8333-333333333333';
const receiptObjectId = 'ffffffff-ffff-4fff-8fff-ffffffffffff';
const receiptUpload = {
  method: 'PUT',
  url: `http://127.0.0.1:9000/media/objects/${receiptObjectId}`,
  headers: { 'Content-Type': 'application/pdf', 'Content-Length': '4' },
};

type PaymentMarker = {
  month: string;
  status: 'open' | 'receipt_attached' | 'confirmed';
  receipt_object_id: string | null;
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

function isPaymentUrl(url: string, month: string): boolean {
  return url.endsWith(`/v1/apartments/${apartmentId}/payments/${month}`);
}

function isTasksUrl(url: string): boolean {
  return url.includes(`/v1/apartments/${apartmentId}/tasks`) && !url.includes('/completion');
}

async function renderPayment() {
  await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
  await renderRouter(routes, { initialUrl: `/apartments/${apartmentId}/payments` });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

async function renderCalendar() {
  await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
  await renderRouter(routes, { initialUrl: `/apartments/${apartmentId}/calendar` });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

describe('payment and receipt', () => {
  const fetchMock = jest.fn<ReturnType<typeof fetch>, Parameters<typeof fetch>>();
  const today = localIsoDate();
  const month = monthOf(today);
  const monthDue = lastDayOf(month);
  const twoSides = [
    { user_id: landlordId, role: 'landlord' as const, owner: true },
    { user_id: userId, role: 'tenant' as const, owner: true },
  ];

  beforeEach(async () => {
    fetchMock.mockReset();
    globalThis.fetch = fetchMock as unknown as typeof fetch;
    queryClient.clear();
    queryClient.setDefaultOptions({ queries: { retry: false } });
    clearPendingPhone();
    setFilePickerForTests(null);
    useSessionStore.getState().setStatus('unknown');
  });

  afterEach(() => {
    queryClient.setDefaultOptions({ queries: { retry: 1 } });
    setFilePickerForTests(null);
  });

  it('lets a tenant attach a PDF receipt and keeps the two-sided month open', async () => {
    const pdf = await stubPdfFile();
    setFilePickerForTests({
      pickPhoto: async () => pdf,
      pickDocument: async () => pdf,
    });
    let payment: PaymentMarker = { month, status: 'open', receipt_object_id: null };
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody('tenant', twoSides));
      }
      if (isPaymentUrl(url, month) && method === 'GET') {
        return jsonResponse(200, payment);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/payments/${month}/receipt`) &&
        method === 'POST'
      ) {
        expect(JSON.parse(String(init?.body))).toEqual({
          content_type: 'application/pdf',
          byte_size: pdf.byteSize,
        });
        expect(new Headers(init?.headers).get('Idempotency-Key')).toBeTruthy();
        return jsonResponse(200, { status: 'awaiting_upload', upload: receiptUpload });
      }
      if (url === receiptUpload.url && method === 'PUT') {
        return new Response(null, { status: 200 });
      }
      if (url.endsWith(`/v1/objects/${receiptObjectId}/completion`) && method === 'POST') {
        payment = { month, status: 'receipt_attached', receipt_object_id: receiptObjectId };
        return jsonResponse(200, { object_id: receiptObjectId, status: 'committed' });
      }
      if (url.endsWith(`/v1/objects/${receiptObjectId}`) && method === 'GET') {
        return new Response(pdf.blob, {
          status: 200,
          headers: { 'Content-Type': 'application/pdf' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPayment();
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Платёж' })).toBeOnTheScreen();
    });
    expect(screen.getByText(`Месяц: ${formatMonth(month)}`)).toBeOnTheScreen();
    expect(screen.getByText('Месяц открыт')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Подтвердить платёж' })).not.toBeOnTheScreen();

    await fireEvent.press(screen.getByRole('button', { name: 'Приложить чек' }));
    await waitFor(() => {
      expect(screen.getByText('Чек выбран')).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Сохранить чек' }));
    await waitFor(() => {
      expect(screen.getByText('Чек приложен, месяц ещё открыт')).toBeOnTheScreen();
    });
    await waitFor(() => {
      expect(screen.getByText('Чек PDF приложен')).toBeOnTheScreen();
    });
    expect(screen.getByRole('button', { name: 'Внести платёж' })).toBeOnTheScreen();
  });

  it('shows a mocked landlord the tenant PDF receipt while the month stays open', async () => {
    const pdf = await stubPdfFile();
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody('landlord', twoSides));
      }
      if (isPaymentUrl(url, month) && method === 'GET') {
        return jsonResponse(200, {
          month,
          status: 'receipt_attached',
          receipt_object_id: receiptObjectId,
        });
      }
      if (url.endsWith(`/v1/objects/${receiptObjectId}`) && method === 'GET') {
        return new Response(pdf.blob, {
          status: 200,
          headers: { 'Content-Type': 'application/pdf' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPayment();
    await waitFor(() => {
      expect(screen.getByText('Чек приложен, месяц ещё открыт')).toBeOnTheScreen();
    });
    await waitFor(() => {
      expect(screen.getByText('Чек PDF приложен')).toBeOnTheScreen();
    });
    expect(screen.getByRole('button', { name: 'Подтвердить платёж' })).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Внести платёж' })).not.toBeOnTheScreen();
  });

  it('shows a PNG receipt image after attach', async () => {
    const png = await stubPngFile();
    setFilePickerForTests({
      pickPhoto: async () => png,
      pickDocument: async () => png,
    });
    let payment: PaymentMarker = { month, status: 'open', receipt_object_id: null };
    const pngUpload = {
      ...receiptUpload,
      headers: { 'Content-Type': 'image/png', 'Content-Length': String(png.byteSize) },
    };
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('tenant', [{ user_id: userId, role: 'tenant', owner: true }]),
        );
      }
      if (isPaymentUrl(url, month) && method === 'GET') {
        return jsonResponse(200, payment);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/payments/${month}/receipt`) &&
        method === 'POST'
      ) {
        return jsonResponse(200, { status: 'awaiting_upload', upload: pngUpload });
      }
      if (url === pngUpload.url && method === 'PUT') {
        return new Response(null, { status: 200 });
      }
      if (url.endsWith(`/v1/objects/${receiptObjectId}/completion`) && method === 'POST') {
        payment = { month, status: 'receipt_attached', receipt_object_id: receiptObjectId };
        return jsonResponse(200, { object_id: receiptObjectId, status: 'committed' });
      }
      if (url.endsWith(`/v1/objects/${receiptObjectId}`) && method === 'GET') {
        return new Response(png.blob, {
          status: 200,
          headers: { 'Content-Type': 'image/png' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPayment();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить чек' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить чек' }));
    await waitFor(() => {
      expect(screen.getByText('Чек выбран')).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Сохранить чек' }));
    await waitFor(() => {
      expect(screen.getByLabelText('Чек платежа')).toBeOnTheScreen();
    });
  });

  it('keeps the month open when a tenant submits while a landlord is present', async () => {
    const submissions: string[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody('tenant', twoSides));
      }
      if (isPaymentUrl(url, month) && method === 'GET') {
        return jsonResponse(200, { month, status: 'open', receipt_object_id: null });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/payments/${month}/submission`) &&
        method === 'POST'
      ) {
        submissions.push(url);
        return jsonResponse(409, { error: { code: 'conflict', message: 'two sides' } });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPayment();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Внести платёж' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Внести платёж' }));
    await waitFor(() => {
      expect(
        screen.getByText('Пока есть арендодатель, взнос нанимателя месяц не закрывает.'),
      ).toBeOnTheScreen();
    });
    expect(screen.getByText('Месяц открыт')).toBeOnTheScreen();
    expect(screen.queryByText('Платёж месяца закрыт')).not.toBeOnTheScreen();
    expect(submissions).toHaveLength(1);
  });

  it('closes the month when the landlord confirms without a receipt', async () => {
    let payment: PaymentMarker = { month, status: 'open', receipt_object_id: null };
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody('landlord', twoSides));
      }
      if (isPaymentUrl(url, month) && method === 'GET') {
        return jsonResponse(200, payment);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/payments/${month}/confirmation`) &&
        method === 'POST'
      ) {
        expect(new Headers(init?.headers).get('Idempotency-Key')).toBeTruthy();
        payment = { month, status: 'confirmed', receipt_object_id: null };
        return jsonResponse(200, payment);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPayment();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Подтвердить платёж' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Подтвердить платёж' }));
    await waitFor(() => {
      expect(screen.getByText('Платёж месяца закрыт')).toBeOnTheScreen();
    });
    expect(screen.queryByRole('button', { name: 'Подтвердить платёж' })).not.toBeOnTheScreen();
  });

  it('closes a tenant-only month on submit without a receipt', async () => {
    let payment: PaymentMarker = { month, status: 'open', receipt_object_id: null };
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('tenant', [{ user_id: userId, role: 'tenant', owner: true }]),
        );
      }
      if (isPaymentUrl(url, month) && method === 'GET') {
        return jsonResponse(200, payment);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/payments/${month}/submission`) &&
        method === 'POST'
      ) {
        payment = { month, status: 'confirmed', receipt_object_id: null };
        return jsonResponse(200, payment);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPayment();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Внести платёж' })).toBeOnTheScreen();
    });
    expect(screen.queryByRole('button', { name: 'Подтвердить платёж' })).not.toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('button', { name: 'Внести платёж' }));
    await waitFor(() => {
      expect(screen.getByText('Платёж месяца закрыт')).toBeOnTheScreen();
    });
  });

  it('lets a live-in resident submit the month payment', async () => {
    let payment: PaymentMarker = { month, status: 'open', receipt_object_id: null };
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('resident', [{ user_id: userId, role: 'resident', owner: true }]),
        );
      }
      if (isPaymentUrl(url, month) && method === 'GET') {
        return jsonResponse(200, payment);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/payments/${month}/submission`) &&
        method === 'POST'
      ) {
        payment = { month, status: 'confirmed', receipt_object_id: null };
        return jsonResponse(200, payment);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPayment();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Внести платёж' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Внести платёж' }));
    await waitFor(() => {
      expect(screen.getByText('Платёж месяца закрыт')).toBeOnTheScreen();
    });
  });

  it('shows the closed payment task after returning to the calendar', async () => {
    let payment: PaymentMarker = { month, status: 'open', receipt_object_id: null };
    let taskStatus: 'open' | 'closed' = 'open';
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('tenant', [{ user_id: userId, role: 'tenant', owner: true }]),
        );
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [] });
      }
      if (isTasksUrl(url) && method === 'GET') {
        return jsonResponse(200, {
          tasks: [
            {
              id: paymentTaskId,
              kind: 'payment',
              status: taskStatus,
              month,
              due_on: monthDue,
            },
          ],
        });
      }
      if (isPaymentUrl(url, month) && method === 'GET') {
        return jsonResponse(200, payment);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/payments/${month}/submission`) &&
        method === 'POST'
      ) {
        payment = { month, status: 'confirmed', receipt_object_id: null };
        taskStatus = 'closed';
        return jsonResponse(200, payment);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderCalendar();
    await waitFor(() => {
      expect(screen.getByText(`Платёж, открыта, срок ${formatReadOn(monthDue)}`)).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('link', { name: 'Открыть платёж' }));
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Внести платёж' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Внести платёж' }));
    await waitFor(() => {
      expect(screen.getByText('Платёж месяца закрыт')).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('link', { name: 'К календарю' }));
    await waitFor(() => {
      expect(screen.getByText(`Платёж, закрыта, срок ${formatReadOn(monthDue)}`)).toBeOnTheScreen();
    });
  });

  it('does not mark the receipt saved when the upload is interrupted', async () => {
    const pdf = await stubPdfFile();
    setFilePickerForTests({
      pickPhoto: async () => pdf,
      pickDocument: async () => pdf,
    });
    const completions: string[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('tenant', [{ user_id: userId, role: 'tenant', owner: true }]),
        );
      }
      if (isPaymentUrl(url, month) && method === 'GET') {
        return jsonResponse(200, { month, status: 'open', receipt_object_id: null });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/payments/${month}/receipt`) &&
        method === 'POST'
      ) {
        return jsonResponse(200, { status: 'awaiting_upload', upload: receiptUpload });
      }
      if (url === receiptUpload.url && method === 'PUT') {
        return new Response(null, { status: 500 });
      }
      if (url.includes('/completion') && method === 'POST') {
        completions.push(url);
        return jsonResponse(200, { object_id: receiptObjectId, status: 'committed' });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPayment();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить чек' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить чек' }));
    await waitFor(() => {
      expect(screen.getByText('Чек выбран')).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Сохранить чек' }));
    await waitFor(() => {
      expect(screen.getByText('Не получилось сохранить чек. Платёж не записан.')).toBeOnTheScreen();
    });
    expect(screen.getByText('Месяц открыт')).toBeOnTheScreen();
    expect(screen.queryByText('Чек PDF приложен')).not.toBeOnTheScreen();
    expect(screen.queryByText('Чек приложен, месяц ещё открыт')).not.toBeOnTheScreen();
    expect(completions).toEqual([]);
  });

  it('shows the size prohibition when the picked receipt is larger than 20 MB', async () => {
    setFilePickerForTests({
      pickPhoto: async () => {
        throw new FilePickError('too_large');
      },
      pickDocument: async () => {
        throw new FilePickError('too_large');
      },
    });
    const receiptPosts: string[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('tenant', [{ user_id: userId, role: 'tenant', owner: true }]),
        );
      }
      if (isPaymentUrl(url, month) && method === 'GET') {
        return jsonResponse(200, { month, status: 'open', receipt_object_id: null });
      }
      if (url.includes('/receipt') && method === 'POST') {
        receiptPosts.push(url);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPayment();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить чек' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить чек' }));
    await waitFor(() => {
      expect(screen.getByText('Файл больше 20 МБ не сохраняется.')).toBeOnTheScreen();
    });
    expect(screen.getByText('Месяц открыт')).toBeOnTheScreen();
    expect(receiptPosts).toEqual([]);
  });

  it('shows the type prohibition when the picked receipt is not JPEG, PNG or PDF', async () => {
    setFilePickerForTests({
      pickPhoto: async () => {
        throw new FilePickError('unsupported_type');
      },
      pickDocument: async () => {
        throw new FilePickError('unsupported_type');
      },
    });
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('tenant', [{ user_id: userId, role: 'tenant', owner: true }]),
        );
      }
      if (isPaymentUrl(url, month) && method === 'GET') {
        return jsonResponse(200, { month, status: 'open', receipt_object_id: null });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPayment();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить чек' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить чек' }));
    await waitFor(() => {
      expect(screen.getByText('Можно сохранить только JPG, PNG или PDF.')).toBeOnTheScreen();
    });
    expect(screen.getByText('Месяц открыт')).toBeOnTheScreen();
  });
});
