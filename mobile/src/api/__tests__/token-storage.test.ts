import { Platform } from 'react-native';
import * as SecureStore from 'expo-secure-store';

import {
  clearSessionTokens,
  getAccessToken,
  getRefreshToken,
  saveSessionTokens,
} from '@/api/token-storage';

describe('token storage', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  afterEach(() => {
    Object.defineProperty(Platform, 'OS', { configurable: true, value: 'ios' });
    globalThis.localStorage?.clear();
  });

  it('stores tokens in SecureStore on native', async () => {
    await saveSessionTokens({ accessToken: 'access-1', refreshToken: 'refresh-1' });

    expect(SecureStore.setItemAsync).toHaveBeenCalled();
    await expect(getAccessToken()).resolves.toBe('access-1');
    await expect(getRefreshToken()).resolves.toBe('refresh-1');

    await clearSessionTokens();
    await expect(getAccessToken()).resolves.toBeNull();
  });

  it('falls back to localStorage on web', async () => {
    Object.defineProperty(Platform, 'OS', { configurable: true, value: 'web' });

    await saveSessionTokens({ accessToken: 'web-access', refreshToken: 'web-refresh' });

    await expect(getAccessToken()).resolves.toBe('web-access');
    await expect(getRefreshToken()).resolves.toBe('web-refresh');
    expect(SecureStore.setItemAsync).not.toHaveBeenCalled();
  });
});
