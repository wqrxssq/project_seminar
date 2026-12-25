// Expo inlines only a static `process.env.EXPO_PUBLIC_*` property access.
const fallbackApiUrl = 'http://localhost:8080';

export function getApiBaseUrl(): string {
  const fromEnv = process.env.EXPO_PUBLIC_API_URL;
  if (fromEnv !== undefined && fromEnv !== '') {
    return fromEnv.replace(/\/$/, '');
  }
  return fallbackApiUrl;
}
