import { createSession, listStories } from '@/api/generated';
import { apiFetch, resetApiClientForTests } from '@/api/mutator';
import { persistSession } from '@/api/session';
import { getAccessToken, getRefreshToken } from '@/api/token-storage';
import { useSessionStore } from '@/stores/session-store';

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('apiFetch session refresh', () => {
  const fetchMock = jest.fn<ReturnType<typeof fetch>, Parameters<typeof fetch>>();

  beforeEach(async () => {
    resetApiClientForTests();
    fetchMock.mockReset();
    globalThis.fetch = fetchMock as unknown as typeof fetch;
    useSessionStore.getState().setStatus('unknown');
    await persistSession({ accessToken: 'expired-access', refreshToken: 'refresh-1' });
  });

  it('refreshes once after 401 and retries the original call', async () => {
    fetchMock
      .mockResolvedValueOnce(jsonResponse(401, { error: { code: 'unauthorized', message: 'no' } }))
      .mockResolvedValueOnce(
        jsonResponse(200, {
          access_token: 'fresh-access',
          refresh_token: 'refresh-2',
          expires_in: 900,
        }),
      )
      .mockResolvedValueOnce(jsonResponse(200, { stories: [] }));

    const result = await listStories();

    expect(result.status).toBe(200);
    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(String(fetchMock.mock.calls[1]?.[0])).toContain('/v1/auth/sessions/refresh');
    const retryInit = fetchMock.mock.calls[2]?.[1];
    expect(new Headers(retryInit?.headers).get('Authorization')).toBe('Bearer fresh-access');
    await expect(getAccessToken()).resolves.toBe('fresh-access');
    await expect(getRefreshToken()).resolves.toBe('refresh-2');
  });

  it('does not refresh a second time when refresh itself is 401', async () => {
    fetchMock
      .mockResolvedValueOnce(jsonResponse(401, { error: { code: 'unauthorized', message: 'no' } }))
      .mockResolvedValueOnce(jsonResponse(401, { error: { code: 'unauthorized', message: 'no' } }));

    const result = await listStories();

    expect(result.status).toBe(401);
    expect(fetchMock).toHaveBeenCalledTimes(2);
    await expect(getAccessToken()).resolves.toBeNull();
    expect(useSessionStore.getState().status).toBe('signedOut');
  });

  it('reuses the same Idempotency-Key when retrying an unsafe call', async () => {
    fetchMock
      .mockResolvedValueOnce(jsonResponse(401, { error: { code: 'unauthorized', message: 'no' } }))
      .mockResolvedValueOnce(
        jsonResponse(200, {
          access_token: 'fresh-access',
          refresh_token: 'refresh-2',
          expires_in: 900,
        }),
      )
      .mockResolvedValueOnce(new Response(null, { status: 204 }));

    await apiFetch('http://localhost:8080/v1/apartments', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ role: 'resident' }),
    });

    const firstKey = new Headers(fetchMock.mock.calls[0]?.[1]?.headers).get('Idempotency-Key');
    const retryKey = new Headers(fetchMock.mock.calls[2]?.[1]?.headers).get('Idempotency-Key');
    expect(firstKey).toBeTruthy();
    expect(retryKey).toBe(firstKey);
  });

  it('shares one refresh across concurrent 401 responses', async () => {
    let refreshCalls = 0;
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      if (url.includes('/v1/auth/sessions/refresh')) {
        refreshCalls += 1;
        await new Promise((resolve) => {
          setTimeout(resolve, 20);
        });
        return jsonResponse(200, {
          access_token: 'fresh-access',
          refresh_token: 'refresh-2',
          expires_in: 900,
        });
      }
      const authorization = new Headers(init?.headers).get('Authorization');
      if (authorization === 'Bearer fresh-access') {
        return jsonResponse(200, { stories: [] });
      }
      return jsonResponse(401, { error: { code: 'unauthorized', message: 'no' } });
    });

    const [first, second] = await Promise.all([listStories(), listStories()]);

    expect(first.status).toBe(200);
    expect(second.status).toBe(200);
    expect(refreshCalls).toBe(1);
  });

  it('does not refresh or clear the session when a wrong sign-in code returns 401', async () => {
    fetchMock.mockResolvedValueOnce(
      jsonResponse(401, { error: { code: 'unauthorized', message: 'invalid sign-in code' } }),
    );

    const result = await createSession({ phone: '+79991234567', code: '000000' });

    expect(result.status).toBe(401);
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(String(fetchMock.mock.calls[0]?.[0])).toContain('/v1/auth/sessions');
    expect(String(fetchMock.mock.calls[0]?.[0])).not.toContain('/refresh');
    await expect(getAccessToken()).resolves.toBe('expired-access');
    await expect(getRefreshToken()).resolves.toBe('refresh-1');
    expect(useSessionStore.getState().status).toBe('signedIn');
  });
});
