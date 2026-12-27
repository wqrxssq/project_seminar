import '@/shared/i18n';

import { QueryClientProvider } from '@tanstack/react-query';
import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect } from 'react';
import { useTranslation } from 'react-i18next';

import { queryClient } from '@/api/query-client';
import { hydrateSession } from '@/api/session';
import { colors } from '@/shared/theme/tokens';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';
import { useSessionStore } from '@/stores/session-store';

function SessionLoading() {
  const { t } = useTranslation();
  return (
    <Screen>
      <Text>{t('auth.loading')}</Text>
    </Screen>
  );
}

function RootNavigator() {
  const status = useSessionStore((state) => state.status);

  if (status === 'unknown') {
    return <SessionLoading />;
  }

  return (
    <Stack
      screenOptions={{ headerShown: false, contentStyle: { backgroundColor: colors.background } }}
    >
      <Stack.Protected guard={status === 'signedIn'} redirectTo="sign-in">
        <Stack.Screen name="index" />
        <Stack.Screen name="apartments/[apartmentId]" />
        <Stack.Screen name="apartments/[apartmentId]/calendar" />
        <Stack.Screen name="apartments/[apartmentId]/payments" />
        <Stack.Screen name="apartments/[apartmentId]/documents" />
        <Stack.Screen name="apartments/[apartmentId]/members" />
        <Stack.Screen name="apartments/[apartmentId]/meters/[meterId]" />
        <Stack.Screen name="landlord" />
        <Stack.Screen name="stories/index" />
        <Stack.Screen name="stories/[storyId]" />
      </Stack.Protected>
      <Stack.Protected guard={status === 'signedOut'} redirectTo="index">
        <Stack.Screen name="sign-in" />
        <Stack.Screen name="verify" />
      </Stack.Protected>
    </Stack>
  );
}

export default function RootLayout() {
  useEffect(() => {
    void hydrateSession();
  }, []);

  return (
    <QueryClientProvider client={queryClient}>
      <StatusBar style="dark" />
      <RootNavigator />
    </QueryClientProvider>
  );
}
