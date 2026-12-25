import {
  clearSessionTokens,
  getRefreshToken,
  saveSessionTokens,
  type SessionTokens,
} from '@/api/token-storage';
import { useSessionStore } from '@/stores/session-store';

export async function hydrateSession(): Promise<void> {
  const refreshToken = await getRefreshToken();
  useSessionStore.getState().setStatus(refreshToken ? 'signedIn' : 'signedOut');
}

export async function persistSession(tokens: SessionTokens): Promise<void> {
  await saveSessionTokens(tokens);
  useSessionStore.getState().setStatus('signedIn');
}

export async function clearSession(): Promise<void> {
  await clearSessionTokens();
  useSessionStore.getState().setStatus('signedOut');
}
