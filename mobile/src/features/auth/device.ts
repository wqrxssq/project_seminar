import { Platform } from 'react-native';

import type { PutDeviceBodyPlatform } from '@/api/generated/models';

const timezonePattern = /^(UTC|GMT|[A-Za-z_]+\/[A-Za-z0-9_+\-]+(\/[A-Za-z0-9_+\-]+)?)$/;

// OpenAPI accepts only ios|android. Expo web is neither, so UI checks send ios.
export function devicePlatform(): PutDeviceBodyPlatform {
  return Platform.OS === 'android' ? 'android' : 'ios';
}

// Real APNs/FCM tokens arrive in M16. These stubs satisfy minLength 1.
export function stubPushToken(): string {
  return Platform.OS === 'web' ? 'web-ui-stub' : 'm2-native-stub';
}

export function deviceTimezone(): string {
  const timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  if (typeof timeZone === 'string' && timezonePattern.test(timeZone)) {
    return timeZone;
  }
  return 'UTC';
}
