import { persistSession } from '@/api/session';
import { stubJpegFile, stubPdfFile } from '@/services/file-picker-stub';
import { attachReceiptAndUpload, createDocumentAndUpload } from '@/services/file-commands';
import {
  blobsEqual,
  completeUploadedObject,
  downloadObject,
  ObjectTransferError,
  objectIdFromUpload,
  putPresigned,
  uploadAndComplete,
} from '@/services/object-upload';
import { blobFromBytes } from '@/services/picked-file';

const objectId = 'ffffffff-ffff-4fff-8fff-ffffffffffff';
const upload = {
  method: 'PUT' as const,
  url: `http://127.0.0.1:9000/media/objects/${objectId}`,
  headers: {
    'Content-Type': 'image/jpeg',
    'Content-Length': '4',
    Host: '127.0.0.1:9000',
  },
};

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('object upload and download', () => {
  const fetchMock = jest.fn<ReturnType<typeof fetch>, Parameters<typeof fetch>>();

  beforeEach(async () => {
    fetchMock.mockReset();
    globalThis.fetch = fetchMock as unknown as typeof fetch;
    await persistSession({ accessToken: 'access-1', refreshToken: 'refresh-1' });
  });

  it('reads the object id from the presigned URL', () => {
    expect(objectIdFromUpload(upload)).toBe(objectId);
  });

  it('PUTs bytes with signed headers and skips Content-Length', async () => {
    fetchMock.mockImplementation(async () => new Response(null, { status: 200 }));
    const file = await stubJpegFile();
    await putPresigned(upload, file.blob);
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [, init] = fetchMock.mock.calls[0] ?? [];
    const headers = new Headers(init?.headers);
    expect(init?.method).toBe('PUT');
    expect(headers.get('Content-Type')).toBe('image/jpeg');
    expect(headers.get('Content-Length')).toBeNull();
    expect(headers.get('Authorization')).toBeNull();
    expect(headers.get('Idempotency-Key')).toBeNull();
  });

  it('does not complete when the PUT is dropped', async () => {
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url.includes('/media/objects/')) {
        return new Response(null, { status: 500 });
      }
      return jsonResponse(500, { error: { code: 'internal', message: 'unexpected' } });
    });
    const file = await stubJpegFile();
    await expect(uploadAndComplete(upload, objectId, file.blob)).rejects.toBeInstanceOf(
      ObjectTransferError,
    );
    expect(fetchMock.mock.calls.some(([input]) => String(input).includes('/completion'))).toBe(
      false,
    );
  });

  it('treats a rejected completion as a failed save', async () => {
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/objects/${objectId}/completion`) && method === 'POST') {
        return jsonResponse(200, {
          object_id: objectId,
          status: 'rejected',
          reject_reason: 'photo must be JPEG or PNG',
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });
    await expect(completeUploadedObject(objectId)).rejects.toMatchObject({
      code: 'rejected',
      rejectReason: 'photo must be JPEG or PNG',
    });
  });

  it('downloads the same bytes that were uploaded', async () => {
    const file = await stubJpegFile();
    fetchMock.mockImplementation(async (input) => {
      const url = String(input);
      if (url.endsWith(`/v1/objects/${objectId}`)) {
        return new Response(file.blob, {
          status: 200,
          headers: { 'Content-Type': 'image/jpeg' },
        });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });
    const downloaded = await downloadObject(objectId);
    await expect(blobsEqual(downloaded, file.blob)).resolves.toBe(true);
  });

  it('uploads a receipt through the shared PUT and completion', async () => {
    const file = await stubPdfFile();
    const apartmentId = '11111111-1111-4111-8111-111111111111';
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (
        url.endsWith(`/v1/apartments/${apartmentId}/payments/2026-12/receipt`) &&
        method === 'POST'
      ) {
        return jsonResponse(200, { status: 'awaiting_upload', upload });
      }
      if (url.includes('/media/objects/') && method === 'PUT') {
        return new Response(null, { status: 200 });
      }
      if (url.endsWith(`/v1/objects/${objectId}/completion`) && method === 'POST') {
        return jsonResponse(200, { object_id: objectId, status: 'committed' });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });
    await expect(attachReceiptAndUpload(apartmentId, '2026-12', file)).resolves.toEqual(
      expect.objectContaining({ status: 'awaiting_upload' }),
    );
  });

  it('uploads a document through the shared PUT and completion', async () => {
    const file = await stubPdfFile();
    const apartmentId = '11111111-1111-4111-8111-111111111111';
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}/documents`) && method === 'POST') {
        return jsonResponse(201, {
          document: {
            id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
            title: 'Гарантия',
            type: 'warranty',
            visibility: 'both_sides',
            status: 'awaiting_upload',
            object_id: objectId,
          },
          upload,
        });
      }
      if (url.includes('/media/objects/') && method === 'PUT') {
        return new Response(null, { status: 200 });
      }
      if (url.endsWith(`/v1/objects/${objectId}/completion`) && method === 'POST') {
        return jsonResponse(200, { object_id: objectId, status: 'committed' });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });
    await expect(
      createDocumentAndUpload(
        apartmentId,
        { title: 'Гарантия', type: 'warranty', visibility: 'both_sides' },
        file,
      ),
    ).resolves.toEqual(
      expect.objectContaining({
        document: expect.objectContaining({ title: 'Гарантия' }),
      }),
    );
  });

  it('compares blobs by bytes', async () => {
    const left = blobFromBytes(Uint8Array.from([0xff, 0xd8, 0xff, 0x01]), 'image/jpeg');
    const right = blobFromBytes(Uint8Array.from([0xff, 0xd8, 0xff, 0x01]), 'image/jpeg');
    await expect(blobsEqual(left, right)).resolves.toBe(true);
  });
});
