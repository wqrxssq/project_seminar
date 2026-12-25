import { createMeter, getReading, listMeters, listReadings, putReading } from '@/api/generated';
import type { CreateMeterRequestKind, Meter, Reading } from '@/api/generated/models';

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

export async function submitMonthReading(
  apartmentId: string,
  meterId: string,
  month: string,
  value: number,
  readOn: string,
): Promise<Reading> {
  const result = await putReading(apartmentId, meterId, month, {
    value,
    read_on: readOn,
  });
  if (result.status !== 200) {
    throw new MetersRequestError(result.status, errorCode(result.data));
  }
  // Photo upload stays awaiting until M7/M8. M6 omits photo, so committed is the only success.
  if (result.data.reading.status !== 'committed') {
    throw new MetersRequestError(200, 'awaiting_upload');
  }
  return result.data.reading;
}
