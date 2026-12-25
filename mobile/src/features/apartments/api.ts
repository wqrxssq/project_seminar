import { createApartment, getApartment, listApartments } from '@/api/generated';
import type { Apartment, CreateApartmentRequestRole } from '@/api/generated/models';

export class ApartmentsRequestError extends Error {
  readonly status: number;
  readonly code: string | undefined;

  constructor(status: number, code?: string) {
    super(`apartments request failed: ${status}`);
    this.name = 'ApartmentsRequestError';
    this.status = status;
    this.code = code;
  }
}

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export function parseApartmentId(value: string | string[] | undefined): string | null {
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

export async function fetchApartments(): Promise<Apartment[]> {
  const result = await listApartments();
  if (result.status !== 200) {
    throw new ApartmentsRequestError(result.status, errorCode(result.data));
  }
  return result.data.apartments;
}

export async function fetchApartment(apartmentId: string): Promise<Apartment> {
  const result = await getApartment(apartmentId);
  if (result.status !== 200) {
    throw new ApartmentsRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}

export async function createApartmentByRole(role: CreateApartmentRequestRole): Promise<Apartment> {
  const result = await createApartment({ role });
  if (result.status !== 201) {
    throw new ApartmentsRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}
