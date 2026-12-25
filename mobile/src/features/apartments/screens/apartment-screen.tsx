import { useQuery } from '@tanstack/react-query';
import { Link, useLocalSearchParams } from 'expo-router';
import { useTranslation } from 'react-i18next';
import { Pressable, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import {
  ApartmentsRequestError,
  fetchApartment,
  parseApartmentId,
} from '@/features/apartments/api';
import { apartmentOwnerKey, apartmentRoleKey } from '@/features/apartments/role-label';
import { minTouchTarget } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

export function ApartmentScreen() {
  const { t } = useTranslation();
  const params = useLocalSearchParams<{ apartmentId?: string | string[] }>();
  const apartmentId = parseApartmentId(params.apartmentId);
  const query = useQuery({
    queryKey: queryKeys.apartment(apartmentId ?? ''),
    queryFn: () => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return fetchApartment(apartmentId);
    },
    enabled: apartmentId !== null,
  });

  const notFound =
    apartmentId === null ||
    (query.error instanceof ApartmentsRequestError &&
      (query.error.status === 404 || query.error.status === 403));
  const rooms = query.data?.rooms ?? [];
  const isOwner =
    query.data?.members?.some((member) => member.owner && member.role === query.data?.role) ??
    false;

  return (
    <Screen>
      <Link href="/" asChild>
        <Pressable
          accessibilityRole="link"
          accessibilityLabel={t('apartments.backToList')}
          style={styles.link}
        >
          <Text variant="link">{t('apartments.backToList')}</Text>
        </Pressable>
      </Link>
      {apartmentId !== null && query.isPending ? <Text>{t('apartments.loading')}</Text> : null}
      {notFound ? <Text accessibilityRole="alert">{t('apartments.errors.notFound')}</Text> : null}
      {query.isError && !notFound ? (
        <>
          <Text accessibilityRole="alert">{t('apartments.errors.loadOne')}</Text>
          <Button
            label={t('apartments.retry')}
            onPress={() => {
              void query.refetch();
            }}
          />
        </>
      ) : null}
      {query.data ? (
        <>
          <Text variant="title" accessibilityRole="header">
            {t('apartments.passportTitle')}
          </Text>
          <Text>{t(apartmentRoleKey(query.data.role))}</Text>
          {isOwner ? <Text>{t(apartmentOwnerKey(query.data.role))}</Text> : null}
          {rooms.length === 0 ? (
            <Text>{t('apartments.emptyRooms')}</Text>
          ) : (
            rooms.map((room) => <Text key={room.id}>{room.name}</Text>)
          )}
        </>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  link: {
    minHeight: minTouchTarget,
    minWidth: minTouchTarget,
    justifyContent: 'center',
    alignSelf: 'flex-start',
  },
});
