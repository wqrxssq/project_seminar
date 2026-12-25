import { Platform } from 'react-native';
import * as SecureStore from 'expo-secure-store';

const accessKey = 'kvartirnik.access_token';
const refreshKey = 'kvartirnik.refresh_token';

export type SessionTokens = {
  accessToken: string;
  refreshToken: string;
};

// SecureStore.isAvailableAsync() is true only on Android and iOS. Expo web
// keeps a session in localStorage so agent UI checks can sign in later.
async function secureStoreAvailable(): Promise<boolean> {
  if (Platform.OS === 'web') {
    return false;
  }
  return SecureStore.isAvailableAsync();
}

const memoryFallback = new Map<string, string>();

function webStorage(): Storage | undefined {
  try {
    return globalThis.localStorage;
  } catch {
    return undefined;
  }
}

async function readValue(key: string): Promise<string | null> {
  if (await secureStoreAvailable()) {
    return SecureStore.getItemAsync(key);
  }
  const stored = webStorage()?.getItem(key);
  if (stored !== undefined && stored !== null) {
    return stored;
  }
  return memoryFallback.get(key) ?? null;
}

async function writeValue(key: string, value: string): Promise<void> {
  if (await secureStoreAvailable()) {
    await SecureStore.setItemAsync(key, value);
    return;
  }
  const storage = webStorage();
  if (storage) {
    storage.setItem(key, value);
    return;
  }
  memoryFallback.set(key, value);
}

async function deleteValue(key: string): Promise<void> {
  if (await secureStoreAvailable()) {
    await SecureStore.deleteItemAsync(key);
    return;
  }
  webStorage()?.removeItem(key);
  memoryFallback.delete(key);
}

export async function getAccessToken(): Promise<string | null> {
  return readValue(accessKey);
}

export async function getRefreshToken(): Promise<string | null> {
  return readValue(refreshKey);
}

export async function saveSessionTokens(tokens: SessionTokens): Promise<void> {
  await writeValue(accessKey, tokens.accessToken);
  await writeValue(refreshKey, tokens.refreshToken);
}

export async function clearSessionTokens(): Promise<void> {
  await deleteValue(accessKey);
  await deleteValue(refreshKey);
}
