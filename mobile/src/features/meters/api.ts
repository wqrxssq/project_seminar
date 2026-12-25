import { createMeter, getReading, listMeters, listReadings, putReading } from '@/api/generated';
import type {
  CreateMeterRequestKind,
  Meter,
  PhotoIntentContentType,
  Reading,
} from '@/api/generated/models';
import { readingPhotoRefusal } from '@/features/meters/reading-photo';
import { uploadAndComplete } from '@/services/object-upload';
import { type PickedFile } from '@/services/picked-file';

export class MetersRequestError extends Error {
  readonly status: number;
  readonly code: string | undefined;

  constructor(status: number, code?: string) {
    super(`meters request failed: ${status}`);
    this.name = 'MetersRequestError';
    this.status = status;
    this.code = code;
  }
}

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export function parseMeterId(value: string | string[] | undefined): string | null {
  const raw = Array.isArray(value) ? value[0] : value;
  if (typeof raw !== 'string' || !uuidPattern.test(raw)) {
    return null;
  }
  return raw;
}

function errorCode(data: unknown): string | undefined {
  if (typeof data !== 'object' || data === null || !('error' in data)) {
    return undefined;
  }
  const error = data.error;
  if (typeof error !== 'object' || error === null || !('code' in error)) {
    return undefined;
  }
  return typeof error.code === 'string' ? error.code : undefined;
}

export async function fetchMeters(apartmentId: string): Promise<Meter[]> {
  const result = await listMeters(apartmentId);
  if (result.status !== 200) {
    throw new MetersRequestError(result.status, errorCode(result.data));
  }
  return result.data.meters;
}

export async function addMeter(
  apartmentId: string,
  kind: CreateMeterRequestKind,
  name?: string,
): Promise<Meter> {
  const result = await createMeter(apartmentId, kind === 'custom' ? { kind, name } : { kind });
  if (result.status !== 201) {
    throw new MetersRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}

export async function fetchReadings(apartmentId: string, meterId: string): Promise<Reading[]> {
  const result = await listReadings(apartmentId, meterId);
  if (result.status !== 200) {
    throw new MetersRequestError(result.status, errorCode(result.data));
  }
  return result.data.readings;
}

export async function fetchMonthReading(
  apartmentId: string,
  meterId: string,
  month: string,
): Promise<Reading | null> {
  const result = await getReading(apartmentId, meterId, month);
  if (result.status === 404) {
    return null;
  }
  if (result.status !== 200) {
    throw new MetersRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}

async function waitForCommittedReading(
  apartmentId: string,
  meterId: string,
  month: string,
  expectedPhotoObjectId: string,
  expectedValue: number,
): Promise<Reading> {
  const deadline = Date.now() + 15_000;
  while (Date.now() < deadline) {
    const reading = await fetchMonthReading(apartmentId, meterId, month);
    // A same-month replace stays committed on the previous photo until inbox
    // writes object.committed. Status alone would return that old row.
    if (
      reading?.status === 'committed' &&
      reading.photo_object_id === expectedPhotoObjectId &&
      reading.value === expectedValue
    ) {
      return reading;
    }
    await new Promise((resolve) => {
      setTimeout(resolve, 300);
    });
  }
  throw new MetersRequestError(404, 'awaiting_upload');
}

export async function submitMonthReading(
  apartmentId: string,
  meterId: string,
  month: string,
  value: number,
  readOn: string,
  photo?: PickedFile,
): Promise<Reading> {
  if (photo) {
    const refusal = readingPhotoRefusal(photo);
    if (refusal === 'pdf') {
      throw new MetersRequestError(400, 'photo_pdf');
    }
    if (refusal === 'too_large') {
      throw new MetersRequestError(400, 'too_large');
    }
    if (refusal === 'unsupported_type') {
      throw new MetersRequestError(400, 'unsupported_type');
    }
  }
  const result = await putReading(apartmentId, meterId, month, {
    value,
    read_on: readOn,
    ...(photo
      ? {
          photo: {
            content_type: photo.contentType as PhotoIntentContentType,
            byte_size: photo.byteSize,
          },
        }
      : {}),
  });
  if (result.status !== 200) {
    throw new MetersRequestError(result.status, errorCode(result.data));
  }
  if (!photo) {
    if (result.data.reading.status !== 'committed') {
      throw new MetersRequestError(200, 'awaiting_upload');
    }
    return result.data.reading;
  }
  const objectId = result.data.reading.photo_object_id;
  const upload = result.data.upload;
  if (result.data.reading.status !== 'awaiting_upload' || !objectId || !upload) {
    throw new MetersRequestError(200, 'awaiting_upload');
  }
  // Bytes must land and completion must succeed before the reading is saved.
  await uploadAndComplete(upload, objectId, photo.blob);
  return waitForCommittedReading(apartmentId, meterId, month, objectId, result.data.reading.value);
}
