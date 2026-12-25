import { createSession, deleteCurrentSession, putDevice, requestSignInCode } from '@/api/generated';
import { queryClient } from '@/api/query-client';
import { clearSession, persistSession } from '@/api/session';
import { devicePlatform, deviceTimezone, stubPushToken } from '@/features/auth/device';
import { clearPendingPhone } from '@/features/auth/pending-phone';

export type AuthFailure = 'invalid' | 'wrong' | 'network' | 'generic';

export async function requestCode(phone: string): Promise<'ok' | AuthFailure> {
  try {
    const result = await requestSignInCode({ phone });
    if (result.status === 202) {
      return 'ok';
    }
    if (result.status === 400) {
      return 'invalid';
    }
    return 'generic';
  } catch {
    return 'network';
  }
}

async function registerDevice(): Promise<void> {
  await putDevice({
    platform: devicePlatform(),
    push_token: stubPushToken(),
    timezone: deviceTimezone(),
  });
}

export async function signInWithCode(phone: string, code: string): Promise<'ok' | AuthFailure> {
  try {
    const result = await createSession({ phone, code });
    if (result.status === 200) {
      await persistSession({
        accessToken: result.data.access_token,
        refreshToken: result.data.refresh_token,
      });
      try {
        await registerDevice();
      } catch {
        // Session is already stored; timezone can be retried on the next launch later.
      }
      clearPendingPhone();
      return 'ok';
    }
    if (result.status === 401) {
      return 'wrong';
    }
    if (result.status === 400) {
      return 'invalid';
    }
    return 'generic';
  } catch {
    return 'network';
  }
}

export async function signOut(): Promise<void> {
  try {
    await deleteCurrentSession();
  } catch {
    // Local logout still proceeds if the revoke call cannot reach the gateway.
  }
  await clearSession();
  queryClient.clear();
  clearPendingPhone();
}
