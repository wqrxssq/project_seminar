import { listLandlordApartments } from '@/api/generated';
import type { LandlordApartment } from '@/api/generated/models';

export class LandlordRequestError extends Error {
  readonly status: number;
  readonly code: string | undefined;

  constructor(status: number, code?: string) {
    super(`landlord request failed: ${status}`);
    this.name = 'LandlordRequestError';
    this.status = status;
    this.code = code;
  }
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

export async function fetchLandlordBoard(month: string): Promise<LandlordApartment[]> {
  const result = await listLandlordApartments({ month });
  if (result.status !== 200) {
    throw new LandlordRequestError(result.status, errorCode(result.data));
  }
  return result.data.apartments;
}
