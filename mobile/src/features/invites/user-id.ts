import { getAccessToken } from '@/api/token-storage';

const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';

function decodeBase64Url(input: string): string | null {
  const normalized = input.replace(/-/g, '+').replace(/_/g, '/').replace(/=+$/, '');
  let output = '';
  for (let i = 0; i < normalized.length; i += 4) {
    const a = alphabet.indexOf(normalized[i] ?? '');
    const b = alphabet.indexOf(normalized[i + 1] ?? '');
    const c = normalized[i + 2] === undefined ? 0 : alphabet.indexOf(normalized[i + 2] ?? '');
    const d = normalized[i + 3] === undefined ? 0 : alphabet.indexOf(normalized[i + 3] ?? '');
    if (a < 0 || b < 0 || c < 0 || d < 0) {
      return null;
    }
    const packed = (a << 18) | (b << 12) | (c << 6) | d;
    output += String.fromCharCode((packed >> 16) & 255);
    if (normalized[i + 2] !== undefined) {
      output += String.fromCharCode((packed >> 8) & 255);
    }
    if (normalized[i + 3] !== undefined) {
      output += String.fromCharCode(packed & 255);
    }
  }
  return output;
}

// Gateway already verified the signature. The client only needs `sub` to
// match GET apartment members; GET does not return the caller's user id.
export function userIdFromAccessToken(token: string): string | null {
  const payload = token.split('.')[1];
  if (!payload) {
    return null;
  }
  const decoded = decodeBase64Url(payload);
  if (!decoded) {
    return null;
  }
  try {
    const parsed: unknown = JSON.parse(decoded);
    if (typeof parsed !== 'object' || parsed === null || !('sub' in parsed)) {
      return null;
    }
    return typeof parsed.sub === 'string' && parsed.sub.length > 0 ? parsed.sub : null;
  } catch {
    return null;
  }
}

export async function currentUserId(): Promise<string | null> {
  const token = await getAccessToken();
  if (!token) {
    return null;
  }
  return userIdFromAccessToken(token);
}
