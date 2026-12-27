import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useRouter } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Pressable, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import type { CreateApartmentRequestRole } from '@/api/generated/models';
import {
  ApartmentsRequestError,
  createApartmentByRole,
  fetchApartments,
} from '@/features/apartments/api';
import { apartmentRoleKey } from '@/features/apartments/role-label';
import { signOut } from '@/features/auth/api';
import { minTouchTarget } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

const createRoles: {
  role: CreateApartmentRequestRole;
  labelKey:
    'apartments.create.tenant' | 'apartments.create.landlord' | 'apartments.create.resident';
}[] = [
  { role: 'tenant', labelKey: 'apartments.create.tenant' },
  { role: 'landlord', labelKey: 'apartments.create.landlord' },
  { role: 'resident', labelKey: 'apartments.create.resident' },
];

export function ApartmentsScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const queryClient = useQueryClient();
  const [createError, setCreateError] = useState<string | null>(null);
  const query = useQuery({
    queryKey: queryKeys.apartments,
    queryFn: fetchApartments,
  });
  const create = useMutation({
    mutationFn: createApartmentByRole,
  });
  const logout = useMutation({
    mutationFn: signOut,
  });

  const onCreate = (role: CreateApartmentRequestRole) => {
    setCreateError(null);
    create.mutate(role, {
      onSuccess: (apartment) => {
        queryClient.setQueryData(queryKeys.apartment(apartment.id), apartment);
        void queryClient.invalidateQueries({ queryKey: queryKeys.apartments });
        router.push({
          pathname: '/apartments/[apartmentId]',
          params: { apartmentId: apartment.id },
        });
      },
      onError: (error) => {
        if (error instanceof ApartmentsRequestError && error.code === 'apartment_limit') {
          setCreateError(t('apartments.errors.limit'));
          return;
        }
        setCreateError(t('apartments.errors.create'));
      },
    });
  };

  return (
    <Screen>
      <Text variant="title" accessibilityRole="header">
        {t('app.name')}
      </Text>
      <Text tone="muted">{t('app.tagline')}</Text>
      <Text>{t('auth.signedIn')}</Text>
      <Text variant="title" accessibilityRole="header">
        {t('apartments.title')}
      </Text>
      {query.isPending ? <Text>{t('apartments.loading')}</Text> : null}
      {query.isError ? (
        <>
          <Text accessibilityRole="alert">{t('apartments.errors.load')}</Text>
          <Button
            label={t('apartments.retry')}
            onPress={() => {
              void query.refetch();
            }}
          />
        </>
      ) : null}
      {query.data?.length === 0 ? <Text>{t('apartments.empty')}</Text> : null}
      {query.data?.map((apartment) => {
        const roleLabel = t(apartmentRoleKey(apartment.role));
        const openLabel = t('apartments.open', { role: roleLabel });
        return (
          <Pressable
            key={apartment.id}
            accessibilityRole="button"
            accessibilityLabel={openLabel}
            onPress={() => {
              router.push({
                pathname: '/apartments/[apartmentId]',
                params: { apartmentId: apartment.id },
              });
            }}
            style={styles.cardPress}
          >
            <Card>
              <Text>{roleLabel}</Text>
            </Card>
          </Pressable>
        );
      })}
      <Text>{t('apartments.createHint')}</Text>
      {createRoles.map(({ role, labelKey }) => (
        <Button
          key={role}
          label={t(labelKey)}
          disabled={create.isPending}
          onPress={() => {
            onCreate(role);
          }}
        />
      ))}
      {createError ? <Text accessibilityRole="alert">{createError}</Text> : null}
      <Link href="/landlord" asChild>
        <Pressable
          accessibilityRole="link"
          accessibilityLabel={t('landlord.open')}
          style={styles.link}
        >
          <Text variant="link">{t('landlord.open')}</Text>
        </Pressable>
      </Link>
      <Link href="/stories" asChild>
        <Pressable
          accessibilityRole="link"
          accessibilityLabel={t('stories.open')}
          style={styles.link}
        >
          <Text variant="link">{t('stories.open')}</Text>
        </Pressable>
      </Link>
      <Button
        label={t('auth.logout')}
        onPress={() => {
          logout.mutate();
        }}
        disabled={logout.isPending}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  cardPress: {
    minHeight: minTouchTarget,
  },
  link: {
    minHeight: minTouchTarget,
    minWidth: minTouchTarget,
    justifyContent: 'center',
    alignSelf: 'flex-start',
  },
});
