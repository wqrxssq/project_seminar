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
import { formatReadOn, localIsoDate, monthOf } from '@/features/meters/calendar';
import { setFilePickerForTests } from '@/services/file-picker';
import { stubJpegFile, stubPdfFile, stubPngFile } from '@/services/file-picker-stub';
import { FilePickError } from '@/services/picked-file';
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
const hotId = 'cccccccc-cccc-4ccc-8ccc-cccccccccccc';
const gasId = 'dddddddd-dddd-4ddd-8ddd-dddddddddddd';
const heatId = 'eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee';

type Meter = { id: string; kind: string; name?: string };
type Reading = {
  meter_id: string;
  month: string;
  value: number;
  read_on: string;
  status: 'committed' | 'awaiting_upload';
  photo_object_id: string | null;
};

const photoObjectId = 'ffffffff-ffff-4fff-8fff-ffffffffffff';
const replacementPhotoObjectId = '99999999-9999-4999-8999-999999999999';
const photoUpload = {
  method: 'PUT',
  url: `http://127.0.0.1:9000/media/objects/${photoObjectId}`,
  headers: { 'Content-Type': 'image/jpeg', 'Content-Length': '4' },
};

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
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

async function renderPassport() {
  await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
  await renderRouter(routes, { initialUrl: `/apartments/${apartmentId}` });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

async function renderMeter(meterId: string) {
  await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
  await renderRouter(routes, {
    initialUrl: `/apartments/${apartmentId}/meters/${meterId}`,
  });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

describe('meters and readings without photo', () => {
  const fetchMock = jest.fn<ReturnType<typeof fetch>, Parameters<typeof fetch>>();
  const today = localIsoDate();
  const month = monthOf(today);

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

  it('renders five meters from GET meters', async () => {
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`)) {
        return jsonResponse(200, {
          meters: [
            { id: electricityId, kind: 'electricity' },
            { id: coldId, kind: 'cold_water' },
            { id: hotId, kind: 'hot_water' },
            { id: gasId, kind: 'gas' },
            { id: heatId, kind: 'custom', name: 'отопление' },
          ],
        });
      }
      return jsonResponse(
        200,
        apartmentBody('tenant', [{ user_id: userId, role: 'tenant', owner: true }]),
      );
    });

    await renderPassport();

    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Счётчики' })).toBeOnTheScreen();
    });
    expect(screen.getByText('Электричество')).toBeOnTheScreen();
    expect(screen.getByText('Холодная вода')).toBeOnTheScreen();
    expect(screen.getByText('Горячая вода')).toBeOnTheScreen();
    expect(screen.getByText('Газ')).toBeOnTheScreen();
    expect(screen.getByText('отопление')).toBeOnTheScreen();
  });

  it('adds electricity, water, gas and custom heating, then shows five meters', async () => {
    let meters: Meter[] = [];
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
        return jsonResponse(200, { meters });
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'POST') {
        const body = JSON.parse(String(init?.body)) as { kind: string; name?: string };
        expect(new Headers(init?.headers).get('Idempotency-Key')).toBeTruthy();
        const created: Meter =
          body.kind === 'electricity'
            ? { id: electricityId, kind: 'electricity' }
            : body.kind === 'cold_water'
              ? { id: coldId, kind: 'cold_water' }
              : body.kind === 'hot_water'
                ? { id: hotId, kind: 'hot_water' }
                : body.kind === 'gas'
                  ? { id: gasId, kind: 'gas' }
                  : { id: heatId, kind: 'custom', name: body.name };
        if (body.kind === 'custom') {
          expect(body).toEqual({ kind: 'custom', name: 'отопление' });
        } else {
          expect(body).toEqual({ kind: body.kind });
        }
        meters = [...meters, created];
        return jsonResponse(201, created);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPassport();
    await waitFor(() => {
      expect(screen.getByText('Счётчиков пока нет.')).toBeOnTheScreen();
    });

    await fireEvent.press(screen.getByRole('button', { name: 'Добавить: Электричество' }));
    await waitFor(() => {
      expect(screen.getByText('Электричество')).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Добавить: Холодная вода' }));
    await waitFor(() => {
      expect(screen.getByText('Холодная вода')).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Добавить: Горячая вода' }));
    await waitFor(() => {
      expect(screen.getByText('Горячая вода')).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Добавить: Газ' }));
    await waitFor(() => {
      expect(screen.getByText('Газ')).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Название своего счётчика'), 'отопление');
    await fireEvent.press(screen.getByRole('button', { name: 'Добавить свой счётчик' }));

    await waitFor(() => {
      expect(screen.getByText('отопление')).toBeOnTheScreen();
    });
    expect(screen.getByText('Электричество')).toBeOnTheScreen();
    expect(screen.getByText('Холодная вода')).toBeOnTheScreen();
    expect(screen.getByText('Горячая вода')).toBeOnTheScreen();
    expect(screen.getByText('Газ')).toBeOnTheScreen();
  });

  it('submits a reading without photo and replaces the same month with one current row', async () => {
    let readings: Reading[] = [];
    const putBodies: unknown[] = [];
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
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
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
        const body = JSON.parse(String(init?.body)) as {
          value: number;
          read_on: string;
          photo?: unknown;
        };
        expect(body.photo).toBeUndefined();
        expect(new Headers(init?.headers).get('Idempotency-Key')).toBeTruthy();
        putBodies.push(body);
        const reading: Reading = {
          meter_id: electricityId,
          month,
          value: body.value,
          read_on: body.read_on,
          status: 'committed',
          photo_object_id: null,
        };
        readings = [reading];
        return jsonResponse(200, { reading });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Электричество' })).toBeOnTheScreen();
    });
    expect(screen.getByText('За этот месяц показания ещё нет.')).toBeOnTheScreen();

    await fireEvent.changeText(screen.getByLabelText('Показание'), '120.5');
    await fireEvent.changeText(screen.getByLabelText('Дата снятия'), today);
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));

    await waitFor(() => {
      expect(screen.getByText(/Текущее показание: 120,5/)).toBeOnTheScreen();
    });

    await fireEvent.changeText(screen.getByLabelText('Показание'), '130');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));

    await waitFor(() => {
      expect(screen.getByText(/Текущее показание: 130/)).toBeOnTheScreen();
    });
    expect(screen.queryByText(/Текущее показание: 120,5/)).not.toBeOnTheScreen();
    expect(readings).toHaveLength(1);
    expect(readings[0]?.value).toBe(130);
    expect(putBodies).toHaveLength(2);
  });

  it('lets a resident submit a reading when there is no tenant', async () => {
    let readings: Reading[] = [];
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
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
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
        const current = readings[0];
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
        return jsonResponse(200, { reading });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Сдать показание' })).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Показание'), '44');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));
    await waitFor(() => {
      expect(screen.getByText(/Текущее показание: 44/)).toBeOnTheScreen();
    });
  });

  it('hides submit for a landlord while a tenant exists and shows the committed reading', async () => {
    const committed: Reading = {
      meter_id: electricityId,
      month,
      value: 88,
      read_on: today,
      status: 'committed',
      photo_object_id: null,
    };
    const putCalls: string[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('landlord', [
            { user_id: landlordId, role: 'landlord', owner: true },
            { user_id: userId, role: 'tenant', owner: true },
          ]),
        );
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings`) &&
        method === 'GET'
      ) {
        return jsonResponse(200, { readings: [committed] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'GET'
      ) {
        return jsonResponse(200, committed);
      }
      if (method === 'PUT') {
        putCalls.push(url);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByText(/Текущее показание: 88/)).toBeOnTheScreen();
    });
    expect(screen.queryByRole('button', { name: 'Сдать показание' })).not.toBeOnTheScreen();
    expect(
      screen.getByText('Сейчас показание сдаёт другая сторона. Здесь видно сохранённую запись.'),
    ).toBeOnTheScreen();
    expect(putCalls).toEqual([]);
  });

  it('submits a JPEG photo, completes the upload and shows the downloaded bytes', async () => {
    const jpeg = await stubJpegFile();
    setFilePickerForTests({
      pickPhoto: async () => jpeg,
      pickDocument: async () => jpeg,
    });
    let readings: Reading[] = [];
    let monthGets = 0;
    const putBodies: unknown[] = [];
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
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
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
        monthGets += 1;
        const current = readings.find((reading) => reading.month === month);
        if (!current || current.status !== 'committed') {
          return jsonResponse(404, { error: { code: 'not_found', message: 'reading not found' } });
        }
        return jsonResponse(200, current);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'PUT'
      ) {
        const body = JSON.parse(String(init?.body)) as {
          value: number;
          read_on: string;
          photo?: { content_type: string; byte_size: number };
        };
        expect(body.photo).toEqual({ content_type: 'image/jpeg', byte_size: jpeg.byteSize });
        putBodies.push(body);
        const pending: Reading = {
          meter_id: electricityId,
          month,
          value: body.value,
          read_on: body.read_on,
          status: 'awaiting_upload',
          photo_object_id: photoObjectId,
        };
        readings = [pending];
        return jsonResponse(200, { reading: pending, upload: photoUpload });
      }
      if (url === photoUpload.url && method === 'PUT') {
        return new Response(null, { status: 200 });
      }
      if (url.endsWith(`/v1/objects/${photoObjectId}/completion`) && method === 'POST') {
        readings = [
          {
            meter_id: electricityId,
            month,
            value: 77,
            read_on: today,
            status: 'committed',
            photo_object_id: photoObjectId,
          },
        ];
        return jsonResponse(200, { object_id: photoObjectId, status: 'committed' });
      }
      if (url.endsWith(`/v1/objects/${photoObjectId}`) && method === 'GET') {
        return new Response(jpeg.blob, {
          status: 200,
          headers: { 'Content-Type': 'image/jpeg' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Электричество' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить фото' }));
    await waitFor(() => {
      expect(screen.getByText('Фото выбрано')).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Показание'), '77');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));
    await waitFor(() => {
      expect(screen.getByText(/Текущее показание: 77/)).toBeOnTheScreen();
    });
    await waitFor(() => {
      expect(screen.getByLabelText('Фото показания')).toBeOnTheScreen();
    });
    expect(putBodies).toHaveLength(1);
    expect(monthGets).toBeGreaterThan(0);
  });

  it('does not treat a dropped photo upload as a saved reading', async () => {
    const jpeg = await stubJpegFile();
    setFilePickerForTests({
      pickPhoto: async () => jpeg,
      pickDocument: async () => jpeg,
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
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings`) &&
        method === 'GET'
      ) {
        return jsonResponse(200, { readings: [] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'GET'
      ) {
        return jsonResponse(404, { error: { code: 'not_found', message: 'reading not found' } });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'PUT'
      ) {
        const pending: Reading = {
          meter_id: electricityId,
          month,
          value: 12,
          read_on: today,
          status: 'awaiting_upload',
          photo_object_id: photoObjectId,
        };
        return jsonResponse(200, { reading: pending, upload: photoUpload });
      }
      if (url === photoUpload.url && method === 'PUT') {
        return new Response(null, { status: 500 });
      }
      if (url.includes('/completion')) {
        throw new Error('completion must not run after a dropped PUT');
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить фото' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить фото' }));
    await waitFor(() => {
      expect(screen.getByText('Фото выбрано')).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Показание'), '12');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));
    await waitFor(() => {
      expect(
        screen.getByText('Не получилось сохранить фото. Показание не записано.'),
      ).toBeOnTheScreen();
    });
    expect(screen.getByText('За этот месяц показания ещё нет.')).toBeOnTheScreen();
    expect(screen.queryByText(/Текущее показание:/)).not.toBeOnTheScreen();
  });

  it('submits a PNG photo, completes the upload and shows the downloaded bytes', async () => {
    const png = await stubPngFile();
    setFilePickerForTests({
      pickPhoto: async () => png,
      pickDocument: async () => png,
    });
    let readings: Reading[] = [];
    const pngUpload = {
      ...photoUpload,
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
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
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
        if (!current || current.status !== 'committed') {
          return jsonResponse(404, { error: { code: 'not_found', message: 'reading not found' } });
        }
        return jsonResponse(200, current);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'PUT'
      ) {
        const body = JSON.parse(String(init?.body)) as {
          value: number;
          read_on: string;
          photo?: { content_type: string; byte_size: number };
        };
        expect(body.photo).toEqual({ content_type: 'image/png', byte_size: png.byteSize });
        const pending: Reading = {
          meter_id: electricityId,
          month,
          value: body.value,
          read_on: body.read_on,
          status: 'awaiting_upload',
          photo_object_id: photoObjectId,
        };
        readings = [pending];
        return jsonResponse(200, { reading: pending, upload: pngUpload });
      }
      if (url === pngUpload.url && method === 'PUT') {
        return new Response(null, { status: 200 });
      }
      if (url.endsWith(`/v1/objects/${photoObjectId}/completion`) && method === 'POST') {
        readings = [
          {
            meter_id: electricityId,
            month,
            value: 51,
            read_on: today,
            status: 'committed',
            photo_object_id: photoObjectId,
          },
        ];
        return jsonResponse(200, { object_id: photoObjectId, status: 'committed' });
      }
      if (url.endsWith(`/v1/objects/${photoObjectId}`) && method === 'GET') {
        return new Response(png.blob, {
          status: 200,
          headers: { 'Content-Type': 'image/png' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить фото' })).toBeOnTheScreen();
    });
    expect(screen.getByText('К показанию можно приложить JPG или PNG.')).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить фото' }));
    await waitFor(() => {
      expect(screen.getByText('Фото выбрано')).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Показание'), '51');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));
    await waitFor(() => {
      expect(screen.getByText(/Текущее показание: 51/)).toBeOnTheScreen();
    });
    await waitFor(() => {
      expect(screen.getByLabelText('Фото показания')).toBeOnTheScreen();
    });
  });

  it('refuses a PDF on submit and leaves the current month reading unchanged', async () => {
    const jpeg = await stubJpegFile();
    const pdf = await stubPdfFile();
    let nextFile = jpeg;
    setFilePickerForTests({
      pickPhoto: async () => nextFile,
      pickDocument: async () => nextFile,
    });
    let readings: Reading[] = [];
    const putBodies: unknown[] = [];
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
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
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
        if (!current || current.status !== 'committed') {
          return jsonResponse(404, { error: { code: 'not_found', message: 'reading not found' } });
        }
        return jsonResponse(200, current);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'PUT'
      ) {
        const body = JSON.parse(String(init?.body)) as {
          value: number;
          read_on: string;
          photo?: { content_type: string; byte_size: number };
        };
        putBodies.push(body);
        const pending: Reading = {
          meter_id: electricityId,
          month,
          value: body.value,
          read_on: body.read_on,
          status: 'awaiting_upload',
          photo_object_id: photoObjectId,
        };
        readings = [pending];
        return jsonResponse(200, { reading: pending, upload: photoUpload });
      }
      if (url === photoUpload.url && method === 'PUT') {
        return new Response(null, { status: 200 });
      }
      if (url.endsWith(`/v1/objects/${photoObjectId}/completion`) && method === 'POST') {
        readings = [
          {
            meter_id: electricityId,
            month,
            value: 77,
            read_on: today,
            status: 'committed',
            photo_object_id: photoObjectId,
          },
        ];
        return jsonResponse(200, { object_id: photoObjectId, status: 'committed' });
      }
      if (url.endsWith(`/v1/objects/${photoObjectId}`) && method === 'GET') {
        return new Response(jpeg.blob, {
          status: 200,
          headers: { 'Content-Type': 'image/jpeg' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить фото' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить фото' }));
    await waitFor(() => {
      expect(screen.getByText('Фото выбрано')).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Показание'), '77');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));
    await waitFor(() => {
      expect(screen.getByText(/Текущее показание: 77/)).toBeOnTheScreen();
    });
    await waitFor(() => {
      expect(screen.getByLabelText('Фото показания')).toBeOnTheScreen();
    });

    nextFile = pdf;
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить фото' }));
    await waitFor(() => {
      expect(screen.getByText('Файл выбран')).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Показание'), '99');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));
    await waitFor(() => {
      expect(
        screen.getByText('Фото показания принимает только JPG или PNG. PDF не сохраняется.'),
      ).toBeOnTheScreen();
    });
    expect(screen.getByText(/Текущее показание: 77/)).toBeOnTheScreen();
    expect(screen.queryByText(/Текущее показание: 99/)).not.toBeOnTheScreen();
    expect(screen.getByLabelText('Фото показания')).toBeOnTheScreen();
    expect(readings).toHaveLength(1);
    expect(readings[0]?.value).toBe(77);
    expect(putBodies).toHaveLength(1);
  });

  it('refuses a PDF on an empty month and leaves the month without a reading', async () => {
    const pdf = await stubPdfFile();
    setFilePickerForTests({
      pickPhoto: async () => pdf,
      pickDocument: async () => pdf,
    });
    const putBodies: unknown[] = [];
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
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings`) &&
        method === 'GET'
      ) {
        return jsonResponse(200, { readings: [] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'GET'
      ) {
        return jsonResponse(404, { error: { code: 'not_found', message: 'reading not found' } });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'PUT'
      ) {
        putBodies.push(JSON.parse(String(init?.body)));
        return jsonResponse(500, { error: { code: 'unexpected', message: 'pdf must not put' } });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByText('За этот месяц показания ещё нет.')).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить фото' }));
    await waitFor(() => {
      expect(screen.getByText('Файл выбран')).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Показание'), '33');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));
    await waitFor(() => {
      expect(
        screen.getByText('Фото показания принимает только JPG или PNG. PDF не сохраняется.'),
      ).toBeOnTheScreen();
    });
    expect(screen.getByText('За этот месяц показания ещё нет.')).toBeOnTheScreen();
    expect(screen.queryByText(/Текущее показание:/)).not.toBeOnTheScreen();
    expect(putBodies).toHaveLength(0);
  });

  it('shows the size prohibition when the picked photo is larger than 20 MB', async () => {
    setFilePickerForTests({
      pickPhoto: async () => {
        throw new FilePickError('too_large');
      },
      pickDocument: async () => {
        throw new FilePickError('too_large');
      },
    });
    const putCalls: string[] = [];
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
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings`) &&
        method === 'GET'
      ) {
        return jsonResponse(200, { readings: [] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'GET'
      ) {
        return jsonResponse(404, { error: { code: 'not_found', message: 'reading not found' } });
      }
      if (method === 'PUT') {
        putCalls.push(url);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить фото' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить фото' }));
    await waitFor(() => {
      expect(screen.getByText('Файл больше 20 МБ не сохраняется.')).toBeOnTheScreen();
    });
    expect(screen.getByText('За этот месяц показания ещё нет.')).toBeOnTheScreen();
    expect(putCalls).toEqual([]);
  });

  it('shows the type prohibition when the picked file is not JPEG, PNG or PDF', async () => {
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
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings`) &&
        method === 'GET'
      ) {
        return jsonResponse(200, { readings: [] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'GET'
      ) {
        return jsonResponse(404, { error: { code: 'not_found', message: 'reading not found' } });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить фото' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить фото' }));
    await waitFor(() => {
      expect(screen.getByText('Можно сохранить только JPG, PNG или PDF.')).toBeOnTheScreen();
    });
    expect(screen.queryByText('Фото выбрано')).not.toBeOnTheScreen();
  });

  it('shows the landlord the same number, date and photo from GET', async () => {
    const jpeg = await stubJpegFile();
    const committed: Reading = {
      meter_id: electricityId,
      month,
      value: 88,
      read_on: today,
      status: 'committed',
      photo_object_id: photoObjectId,
    };
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('landlord', [
            { user_id: landlordId, role: 'landlord', owner: true },
            { user_id: userId, role: 'tenant', owner: true },
          ]),
        );
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings`) &&
        method === 'GET'
      ) {
        return jsonResponse(200, { readings: [committed] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'GET'
      ) {
        return jsonResponse(200, committed);
      }
      if (url.endsWith(`/v1/objects/${photoObjectId}`) && method === 'GET') {
        return new Response(jpeg.blob, {
          status: 200,
          headers: { 'Content-Type': 'image/jpeg' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByText(/Текущее показание: 88/)).toBeOnTheScreen();
    });
    expect(screen.getByText(new RegExp(`дата ${formatReadOn(today)}`))).toBeOnTheScreen();
    await waitFor(() => {
      expect(screen.getByLabelText('Фото показания')).toBeOnTheScreen();
    });
    expect(screen.queryByRole('button', { name: 'Сдать показание' })).not.toBeOnTheScreen();
  });

  it('replaces the same month photo reading with one current row and the new number', async () => {
    const jpeg = await stubJpegFile();
    const png = await stubPngFile();
    let nextFile = jpeg;
    setFilePickerForTests({
      pickPhoto: async () => nextFile,
      pickDocument: async () => nextFile,
    });
    let committed: Reading | null = null;
    let pending: Reading | null = null;
    let queuedCommit: Reading | null = null;
    let revealAt = 0;
    const putBodies: unknown[] = [];
    const replacementUpload = {
      method: 'PUT',
      url: `http://127.0.0.1:9000/media/objects/${replacementPhotoObjectId}`,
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
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings`) &&
        method === 'GET'
      ) {
        return jsonResponse(200, { readings: committed ? [committed] : [] });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'GET'
      ) {
        // Completion returns before metering inbox swaps the committed row.
        if (queuedCommit && Date.now() >= revealAt) {
          committed = queuedCommit;
          queuedCommit = null;
        }
        if (!committed) {
          return jsonResponse(404, { error: { code: 'not_found', message: 'reading not found' } });
        }
        return jsonResponse(200, committed);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'PUT'
      ) {
        const body = JSON.parse(String(init?.body)) as {
          value: number;
          read_on: string;
          photo?: { content_type: string; byte_size: number };
        };
        putBodies.push(body);
        const objectId = committed ? replacementPhotoObjectId : photoObjectId;
        pending = {
          meter_id: electricityId,
          month,
          value: body.value,
          read_on: body.read_on,
          status: 'awaiting_upload',
          photo_object_id: objectId,
        };
        return jsonResponse(200, {
          reading: pending,
          upload: committed ? replacementUpload : photoUpload,
        });
      }
      if ((url === photoUpload.url || url === replacementUpload.url) && method === 'PUT') {
        return new Response(null, { status: 200 });
      }
      if (
        (url.endsWith(`/v1/objects/${photoObjectId}/completion`) ||
          url.endsWith(`/v1/objects/${replacementPhotoObjectId}/completion`)) &&
        method === 'POST'
      ) {
        queuedCommit = {
          meter_id: electricityId,
          month,
          value: pending?.value ?? 0,
          read_on: pending?.read_on ?? today,
          status: 'committed',
          photo_object_id: pending?.photo_object_id ?? photoObjectId,
        };
        revealAt = Date.now() + 450;
        pending = null;
        return jsonResponse(200, {
          object_id: queuedCommit.photo_object_id,
          status: 'committed',
        });
      }
      if (url.endsWith(`/v1/objects/${photoObjectId}`) && method === 'GET') {
        return new Response(jpeg.blob, {
          status: 200,
          headers: { 'Content-Type': 'image/jpeg' },
        });
      }
      if (url.endsWith(`/v1/objects/${replacementPhotoObjectId}`) && method === 'GET') {
        return new Response(png.blob, {
          status: 200,
          headers: { 'Content-Type': 'image/png' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить фото' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить фото' }));
    await waitFor(() => {
      expect(screen.getByText('Фото выбрано')).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Показание'), '77');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));
    await waitFor(
      () => {
        expect(screen.getByText(/Текущее показание: 77/)).toBeOnTheScreen();
      },
      { timeout: 3000 },
    );
    await waitFor(() => {
      expect(screen.getByLabelText('Фото показания')).toBeOnTheScreen();
    });

    nextFile = png;
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить фото' }));
    await waitFor(() => {
      expect(screen.getByText('Фото выбрано')).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Показание'), '80');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));
    await waitFor(
      () => {
        expect(screen.getByText(/Текущее показание: 80/)).toBeOnTheScreen();
      },
      { timeout: 3000 },
    );
    expect(screen.queryByText(/Текущее показание: 77/)).not.toBeOnTheScreen();
    await waitFor(() => {
      expect(screen.getByLabelText('Фото показания')).toBeOnTheScreen();
    });
    expect(committed).toEqual(
      expect.objectContaining({ value: 80, photo_object_id: replacementPhotoObjectId }),
    );
    expect(putBodies).toHaveLength(2);
  });

  it('lets a resident submit a reading with a JPEG photo when there is no tenant', async () => {
    const jpeg = await stubJpegFile();
    setFilePickerForTests({
      pickPhoto: async () => jpeg,
      pickDocument: async () => jpeg,
    });
    let readings: Reading[] = [];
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
        return jsonResponse(200, { meters: [{ id: electricityId, kind: 'electricity' }] });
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
        const current = readings[0];
        if (!current || current.status !== 'committed') {
          return jsonResponse(404, { error: { code: 'not_found', message: 'reading not found' } });
        }
        return jsonResponse(200, current);
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/meters/${electricityId}/readings/${month}`) &&
        method === 'PUT'
      ) {
        const body = JSON.parse(String(init?.body)) as { value: number; read_on: string };
        const pending: Reading = {
          meter_id: electricityId,
          month,
          value: body.value,
          read_on: body.read_on,
          status: 'awaiting_upload',
          photo_object_id: photoObjectId,
        };
        readings = [pending];
        return jsonResponse(200, { reading: pending, upload: photoUpload });
      }
      if (url === photoUpload.url && method === 'PUT') {
        return new Response(null, { status: 200 });
      }
      if (url.endsWith(`/v1/objects/${photoObjectId}/completion`) && method === 'POST') {
        readings = [
          {
            meter_id: electricityId,
            month,
            value: 44,
            read_on: today,
            status: 'committed',
            photo_object_id: photoObjectId,
          },
        ];
        return jsonResponse(200, { object_id: photoObjectId, status: 'committed' });
      }
      if (url.endsWith(`/v1/objects/${photoObjectId}`) && method === 'GET') {
        return new Response(jpeg.blob, {
          status: 200,
          headers: { 'Content-Type': 'image/jpeg' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderMeter(electricityId);
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Сдать показание' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить фото' }));
    await waitFor(() => {
      expect(screen.getByText('Фото выбрано')).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Показание'), '44');
    await fireEvent.press(screen.getByRole('button', { name: 'Сдать показание' }));
    await waitFor(() => {
      expect(screen.getByText(/Текущее показание: 44/)).toBeOnTheScreen();
    });
    await waitFor(() => {
      expect(screen.getByLabelText('Фото показания')).toBeOnTheScreen();
    });
  });
});
