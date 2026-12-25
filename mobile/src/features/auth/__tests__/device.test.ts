import { Platform } from 'react-native';

import { devicePlatform, deviceTimezone, stubPushToken } from '@/features/auth/device';

describe('device registration payload', () => {
  afterEach(() => {
    Object.defineProperty(Platform, 'OS', { configurable: true, value: 'ios' });
  });

  it('uses an IANA timezone from Intl', () => {
    expect(deviceTimezone()).toMatch(
      /^(UTC|GMT|[A-Za-z_]+\/[A-Za-z0-9_+\-]+(\/[A-Za-z0-9_+\-]+)?)$/,
    );
  });

  it('sends a contract platform and stub token on web', () => {
    Object.defineProperty(Platform, 'OS', { configurable: true, value: 'web' });

    expect(devicePlatform()).toBe('ios');
    expect(stubPushToken()).toBe('web-ui-stub');
  });
});
