import { getApiBaseUrl } from '@/api/base-url';
import { clearSession, persistSession } from '@/api/session';
import { getAccessToken, getRefreshToken } from '@/api/token-storage';
import type { Session } from '@/api/generated/models';

export type ErrorType<Error> = Error;

export type BodyType<BodyData> = BodyData;

type FetchEnvelope<T> = T extends { data: infer D; status: infer S }
  ? { data: D; status: S; headers: Headers }
  : T;

const unsafeMethods = new Set(['POST', 'PUT', 'PATCH', 'DELETE']);

let refreshInFlight: Promise<boolean> | null = null;

export function resetApiClientForTests(): void {
  refreshInFlight = null;
}

function requestUrl(url: string): URL {
  return new URL(url, getApiBaseUrl());
}

// Public auth 401 means a bad OTP or refresh body, not an expired access JWT.
function isPublicAuthRequest(url: string): boolean {
  const path = requestUrl(url).pathname;
  return (
    path === '/v1/auth/codes' ||
    path === '/v1/auth/sessions' ||
    path === '/v1/auth/sessions/refresh'
  );
}

function methodOf(options?: RequestInit): string {
  return (options?.method ?? 'GET').toUpperCase();
}

function newIdempotencyKey(): string {
  return crypto.randomUUID();
}

async function authorizedOptions(options?: RequestInit): Promise<RequestInit> {
  const headers = new Headers(options?.headers);
  const accessToken = await getAccessToken();
  if (accessToken) {
    headers.set('Authorization', `Bearer ${accessToken}`);
  }
  if (unsafeMethods.has(methodOf(options)) && !headers.has('Idempotency-Key')) {
    headers.set('Idempotency-Key', newIdempotencyKey());
  }
  return { ...options, headers };
}

function isSession(value: unknown): value is Session {
  if (typeof value !== 'object' || value === null) {
    return false;
  }
  const record = value as Record<string, unknown>;
  return (
    typeof record.access_token === 'string' &&
    typeof record.refresh_token === 'string' &&
    typeof record.expires_in === 'number'
  );
}

async function parseBody(response: Response): Promise<unknown> {
  if (response.status === 204 || response.status === 205) {
    return undefined;
  }
  const contentType = response.headers.get('content-type') ?? '';
  if (contentType.includes('application/json')) {
    return response.json() as Promise<unknown>;
  }
  return response.blob();
}

async function envelope<T>(response: Response): Promise<FetchEnvelope<T>> {
  const data = await parseBody(response);
  return { data, status: response.status, headers: response.headers } as FetchEnvelope<T>;
}

async function refreshSessionOnce(): Promise<boolean> {
  if (refreshInFlight) {
    return refreshInFlight;
  }
  refreshInFlight = (async () => {
    const refreshToken = await getRefreshToken();
    if (!refreshToken) {
      await clearSession();
      return false;
    }
    const response = await fetch(`${getApiBaseUrl()}/v1/auth/sessions/refresh`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken }),
    });
    if (response.status !== 200) {
      await clearSession();
      return false;
    }
    const body: unknown = await response.json();
    if (!isSession(body)) {
      await clearSession();
      return false;
    }
    await persistSession({
      accessToken: body.access_token,
      refreshToken: body.refresh_token,
    });
    return true;
  })().finally(() => {
    refreshInFlight = null;
  });
  return refreshInFlight;
}

export async function apiFetch<T>(url: string, options?: RequestInit): Promise<FetchEnvelope<T>> {
  const firstOptions = await authorizedOptions(options);
  const first = await fetch(url, firstOptions);
  if (first.status !== 401 || isPublicAuthRequest(url)) {
    return envelope<T>(first);
  }
  const refreshed = await refreshSessionOnce();
  if (!refreshed) {
    return envelope<T>(first);
  }
  const retry = await fetch(url, await authorizedOptions(firstOptions));
  return envelope<T>(retry);
}
