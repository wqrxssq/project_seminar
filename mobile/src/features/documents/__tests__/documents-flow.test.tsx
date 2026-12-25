import { fireEvent, renderRouter, screen, waitFor } from 'expo-router/testing-library';

import { queryClient } from '@/api/query-client';
import { persistSession } from '@/api/session';
import Apartment from '@/app/apartments/[apartmentId]';
import Documents from '@/app/apartments/[apartmentId]/documents';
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
import { formatReadOn } from '@/features/meters/calendar';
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
const landlordId = '33333333-3333-4333-8333-333333333333';
const warrantyId = 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa';
const privateId = 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb';
const landlordDocId = 'cccccccc-cccc-4ccc-8ccc-cccccccccccc';
const warrantyObjectId = 'ffffffff-ffff-4fff-8fff-ffffffffffff';
const privateObjectId = 'eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee';
const landlordObjectId = 'dddddddd-dddd-4ddd-8ddd-dddddddddddd';
const warrantyUpload = {
  method: 'PUT',
  url: `http://127.0.0.1:9000/media/objects/${warrantyObjectId}`,
  headers: { 'Content-Type': 'application/pdf', 'Content-Length': '4' },
};

type ListedDocument = {
  id: string;
  title: string;
  type: 'contract' | 'receipt' | 'warranty' | 'manual';
  visibility: 'both_sides' | 'own_side';
  expires_on?: string | null;
  status: 'awaiting_upload' | 'available';
  object_id: string;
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

function isDocumentsUrl(url: string): boolean {
  return url.endsWith(`/v1/apartments/${apartmentId}/documents`);
}

async function renderDocuments() {
  await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
  await renderRouter(routes, { initialUrl: `/apartments/${apartmentId}/documents` });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

async function renderPassport() {
  await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
  await renderRouter(routes, { initialUrl: `/apartments/${apartmentId}` });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

async function fillAndSave(title: string) {
  await fireEvent.changeText(screen.getByLabelText('Название документа'), title);
  await fireEvent.press(screen.getByRole('button', { name: 'Приложить файл' }));
  await waitFor(() => {
    expect(screen.getByText('Файл выбран')).toBeOnTheScreen();
  });
  await fireEvent.press(screen.getByRole('button', { name: 'Сохранить документ' }));
}

describe('documents visibility and deletion', () => {
  const fetchMock = jest.fn<ReturnType<typeof fetch>, Parameters<typeof fetch>>();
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

  it('opens the archive from the apartment passport', async () => {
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
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, { documents: [] });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderPassport();
    await waitFor(() => {
      expect(screen.getByRole('link', { name: 'Документы' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('link', { name: 'Документы' }));
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Документы' })).toBeOnTheScreen();
    });
    expect(screen.getByText('Документов пока нет.')).toBeOnTheScreen();
  });

  it('uploads a PDF warranty for both sides and opens the same file', async () => {
    const pdf = await stubPdfFile();
    setFilePickerForTests({
      pickPhoto: async () => pdf,
      pickDocument: async () => pdf,
    });
    let documents: ListedDocument[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody('tenant', twoSides));
      }
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, { documents });
      }
      if (isDocumentsUrl(url) && method === 'POST') {
        expect(JSON.parse(String(init?.body))).toEqual({
          title: 'Гарантия чайника',
          type: 'warranty',
          visibility: 'both_sides',
          file: { content_type: 'application/pdf', byte_size: pdf.byteSize },
        });
        expect(new Headers(init?.headers).get('Idempotency-Key')).toBeTruthy();
        return jsonResponse(201, {
          document: {
            id: warrantyId,
            title: 'Гарантия чайника',
            type: 'warranty',
            visibility: 'both_sides',
            status: 'awaiting_upload',
            object_id: warrantyObjectId,
          },
          upload: warrantyUpload,
        });
      }
      if (url === warrantyUpload.url && method === 'PUT') {
        return new Response(null, { status: 200 });
      }
      if (url.endsWith(`/v1/objects/${warrantyObjectId}/completion`) && method === 'POST') {
        documents = [
          {
            id: warrantyId,
            title: 'Гарантия чайника',
            type: 'warranty',
            visibility: 'both_sides',
            status: 'available',
            object_id: warrantyObjectId,
          },
        ];
        return jsonResponse(200, { object_id: warrantyObjectId, status: 'committed' });
      }
      if (url.endsWith(`/v1/objects/${warrantyObjectId}`) && method === 'GET') {
        return new Response(pdf.blob, {
          status: 200,
          headers: { 'Content-Type': 'application/pdf' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderDocuments();
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Документы' })).toBeOnTheScreen();
    });
    await fillAndSave('Гарантия чайника');
    await waitFor(() => {
      expect(
        screen.getByText('Гарантия чайника, Гарантия, Виден обеим сторонам'),
      ).toBeOnTheScreen();
    });
    await waitFor(() => {
      expect(screen.getByText('Документ PDF открыт')).toBeOnTheScreen();
    });
  });

  it('sends an optional expiry date and own_side visibility on upload', async () => {
    const pdf = await stubPdfFile();
    setFilePickerForTests({
      pickPhoto: async () => pdf,
      pickDocument: async () => pdf,
    });
    let documents: ListedDocument[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('tenant', [{ user_id: userId, role: 'tenant', owner: true }]),
        );
      }
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, { documents });
      }
      if (isDocumentsUrl(url) && method === 'POST') {
        expect(JSON.parse(String(init?.body))).toEqual({
          title: 'Паспорт',
          type: 'warranty',
          visibility: 'own_side',
          expires_on: '2026-11-30',
          file: { content_type: 'application/pdf', byte_size: pdf.byteSize },
        });
        return jsonResponse(201, {
          document: {
            id: privateId,
            title: 'Паспорт',
            type: 'warranty',
            visibility: 'own_side',
            expires_on: '2026-11-30',
            status: 'awaiting_upload',
            object_id: privateObjectId,
          },
          upload: {
            ...warrantyUpload,
            url: `http://127.0.0.1:9000/media/objects/${privateObjectId}`,
          },
        });
      }
      if (url.includes('/media/objects/') && method === 'PUT') {
        return new Response(null, { status: 200 });
      }
      if (url.endsWith(`/v1/objects/${privateObjectId}/completion`) && method === 'POST') {
        documents = [
          {
            id: privateId,
            title: 'Паспорт',
            type: 'warranty',
            visibility: 'own_side',
            expires_on: '2026-11-30',
            status: 'available',
            object_id: privateObjectId,
          },
        ];
        return jsonResponse(200, { object_id: privateObjectId, status: 'committed' });
      }
      if (url.endsWith(`/v1/objects/${privateObjectId}`) && method === 'GET') {
        return new Response(pdf.blob, {
          status: 200,
          headers: { 'Content-Type': 'application/pdf' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderDocuments();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Только моя сторона' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Только моя сторона' }));
    await fireEvent.changeText(screen.getByLabelText('Дата окончания'), '2026-11-30');
    await fillAndSave('Паспорт');
    await waitFor(() => {
      expect(screen.getByText('Паспорт, Гарантия, Только моя сторона')).toBeOnTheScreen();
    });
    expect(screen.getByText(`Окончание ${formatReadOn('2026-11-30')}`)).toBeOnTheScreen();
  });

  it('shows a mocked landlord the both_sides warranty and hides own_side', async () => {
    const pdf = await stubPdfFile();
    const downloads: string[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody('landlord', twoSides));
      }
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, {
          documents: [
            {
              id: warrantyId,
              title: 'Гарантия чайника',
              type: 'warranty',
              visibility: 'both_sides',
              status: 'available',
              object_id: warrantyObjectId,
            },
          ],
        });
      }
      if (url.endsWith(`/v1/objects/${warrantyObjectId}`) && method === 'GET') {
        downloads.push(url);
        return new Response(pdf.blob, {
          status: 200,
          headers: { 'Content-Type': 'application/pdf' },
        });
      }
      if (url.endsWith(`/v1/objects/${privateObjectId}`) && method === 'GET') {
        downloads.push(url);
        return jsonResponse(403, { error: { code: 'not_a_member', message: 'hidden' } });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderDocuments();
    await waitFor(() => {
      expect(
        screen.getByText('Гарантия чайника, Гарантия, Виден обеим сторонам'),
      ).toBeOnTheScreen();
    });
    expect(screen.queryByText('Паспорт, Гарантия, Только моя сторона')).not.toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('button', { name: 'Открыть: Гарантия чайника' }));
    await waitFor(() => {
      expect(screen.getByText('Документ PDF открыт')).toBeOnTheScreen();
    });
    expect(downloads).toEqual([expect.stringContaining(`/v1/objects/${warrantyObjectId}`)]);
    expect(downloads.some((url) => url.includes(privateObjectId))).toBe(false);
  });

  it('keeps a landlord document when a tenant tries to delete it', async () => {
    const deletes: string[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody('tenant', twoSides));
      }
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, {
          documents: [
            {
              id: landlordDocId,
              title: 'Договор аренды',
              type: 'contract',
              visibility: 'both_sides',
              status: 'available',
              object_id: landlordObjectId,
            },
          ],
        });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/documents/${landlordDocId}`) &&
        method === 'DELETE'
      ) {
        deletes.push(url);
        return jsonResponse(403, { error: { code: 'cannot_delete', message: 'cannot delete' } });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderDocuments();
    await waitFor(() => {
      expect(screen.getByText('Договор аренды, Договор, Виден обеим сторонам')).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Удалить: Договор аренды' }));
    await waitFor(() => {
      expect(screen.getByText('Наниматель не удаляет документ другой стороны.')).toBeOnTheScreen();
    });
    expect(screen.getByText('Договор аренды, Договор, Виден обеим сторонам')).toBeOnTheScreen();
    expect(deletes).toHaveLength(1);
  });

  it('lets a landlord delete a tenant document so it leaves the list', async () => {
    let documents: ListedDocument[] = [
      {
        id: warrantyId,
        title: 'Гарантия чайника',
        type: 'warranty',
        visibility: 'both_sides',
        status: 'available',
        object_id: warrantyObjectId,
      },
    ];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody('landlord', twoSides));
      }
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, { documents });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/documents/${warrantyId}`) &&
        method === 'DELETE'
      ) {
        expect(new Headers(init?.headers).get('Idempotency-Key')).toBeTruthy();
        documents = [];
        return new Response(null, { status: 204 });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderDocuments();
    await waitFor(() => {
      expect(
        screen.getByText('Гарантия чайника, Гарантия, Виден обеим сторонам'),
      ).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Удалить: Гарантия чайника' }));
    await waitFor(() => {
      expect(screen.getByText('Документов пока нет.')).toBeOnTheScreen();
    });
    expect(
      screen.queryByText('Гарантия чайника, Гарантия, Виден обеим сторонам'),
    ).not.toBeOnTheScreen();
  });

  it('lets a tenant-only author delete their own document', async () => {
    let documents: ListedDocument[] = [
      {
        id: warrantyId,
        title: 'Гарантия чайника',
        type: 'warranty',
        visibility: 'both_sides',
        status: 'available',
        object_id: warrantyObjectId,
      },
    ];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('tenant', [{ user_id: userId, role: 'tenant', owner: true }]),
        );
      }
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, { documents });
      }
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/documents/${warrantyId}`) &&
        method === 'DELETE'
      ) {
        documents = [];
        return new Response(null, { status: 204 });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderDocuments();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Удалить: Гарантия чайника' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Удалить: Гарантия чайника' }));
    await waitFor(() => {
      expect(screen.getByText('Документов пока нет.')).toBeOnTheScreen();
    });
  });

  it.each([
    ['landlord', [{ user_id: userId, role: 'landlord' as const, owner: true }]],
    ['resident', [{ user_id: userId, role: 'resident' as const, owner: true }]],
  ] as const)('opens the archive for a %s apartment', async (role, members) => {
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody(role, [...members]));
      }
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, { documents: [] });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderDocuments();
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Документы' })).toBeOnTheScreen();
    });
    expect(screen.getByRole('button', { name: 'Сохранить документ' })).toBeOnTheScreen();
  });

  it('shows a PNG document image after open', async () => {
    const png = await stubPngFile();
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('tenant', [{ user_id: userId, role: 'tenant', owner: true }]),
        );
      }
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, {
          documents: [
            {
              id: warrantyId,
              title: 'Фото щитка',
              type: 'manual',
              visibility: 'both_sides',
              status: 'available',
              object_id: warrantyObjectId,
            },
          ],
        });
      }
      if (url.endsWith(`/v1/objects/${warrantyObjectId}`) && method === 'GET') {
        return new Response(png.blob, {
          status: 200,
          headers: { 'Content-Type': 'image/png' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderDocuments();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Открыть: Фото щитка' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Открыть: Фото щитка' }));
    await waitFor(() => {
      expect(screen.getByLabelText('Файл документа')).toBeOnTheScreen();
    });
  });

  it('does not mark the document saved when the upload is interrupted', async () => {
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
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, { documents: [] });
      }
      if (isDocumentsUrl(url) && method === 'POST') {
        return jsonResponse(201, {
          document: {
            id: warrantyId,
            title: 'Гарантия чайника',
            type: 'warranty',
            visibility: 'both_sides',
            status: 'awaiting_upload',
            object_id: warrantyObjectId,
          },
          upload: warrantyUpload,
        });
      }
      if (url === warrantyUpload.url && method === 'PUT') {
        return new Response(null, { status: 500 });
      }
      if (url.includes('/completion') && method === 'POST') {
        completions.push(url);
        return jsonResponse(200, { object_id: warrantyObjectId, status: 'committed' });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderDocuments();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить файл' })).toBeOnTheScreen();
    });
    await fillAndSave('Гарантия чайника');
    await waitFor(() => {
      expect(
        screen.getByText('Не получилось сохранить документ. Файл не записан.'),
      ).toBeOnTheScreen();
    });
    expect(screen.getByText('Документов пока нет.')).toBeOnTheScreen();
    expect(screen.queryByText('Документ PDF открыт')).not.toBeOnTheScreen();
    expect(completions).toEqual([]);
  });

  it('shows the size prohibition when the picked file is larger than 20 MB', async () => {
    setFilePickerForTests({
      pickPhoto: async () => {
        throw new FilePickError('too_large');
      },
      pickDocument: async () => {
        throw new FilePickError('too_large');
      },
    });
    const posts: string[] = [];
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(
          200,
          apartmentBody('tenant', [{ user_id: userId, role: 'tenant', owner: true }]),
        );
      }
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, { documents: [] });
      }
      if (isDocumentsUrl(url) && method === 'POST') {
        posts.push(url);
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderDocuments();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить файл' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить файл' }));
    await waitFor(() => {
      expect(screen.getByText('Файл больше 20 МБ не сохраняется.')).toBeOnTheScreen();
    });
    expect(screen.getByText('Документов пока нет.')).toBeOnTheScreen();
    expect(posts).toEqual([]);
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
      if (isDocumentsUrl(url) && method === 'GET') {
        return jsonResponse(200, { documents: [] });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });

    await renderDocuments();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Приложить файл' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Приложить файл' }));
    await waitFor(() => {
      expect(screen.getByText('Можно сохранить только JPG, PNG или PDF.')).toBeOnTheScreen();
    });
    expect(screen.getByText('Документов пока нет.')).toBeOnTheScreen();
  });

  it('sends an unsigned user from the documents screen to sign-in', async () => {
    await renderRouter(routes, { initialUrl: `/apartments/${apartmentId}/documents` });
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    });
    expect(screen.queryByRole('header', { name: 'Документы' })).not.toBeOnTheScreen();
  });
});
