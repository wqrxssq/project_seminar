import { useQuery } from '@tanstack/react-query';
import { Link, useRouter } from 'expo-router';
import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { Pressable, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import { fetchLandlordBoard } from '@/features/landlord/api';
import { landlordRoleKey } from '@/features/landlord/role-label';
import { formatMonth, localIsoDate, monthOf } from '@/features/meters/calendar';
import { minTouchTarget } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

export function LandlordBoardScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const today = useMemo(() => localIsoDate(), []);
  const currentMonth = monthOf(today);
  const query = useQuery({
    queryKey: queryKeys.landlordBoard(currentMonth),
    queryFn: () => fetchLandlordBoard(currentMonth),
  });

  return (
    <Screen>
      <Link href="/" asChild>
        <Pressable
          accessibilityRole="link"
          accessibilityLabel={t('landlord.backToList')}
          style={styles.link}
        >
          <Text variant="link">{t('landlord.backToList')}</Text>
        </Pressable>
      </Link>
      <Text variant="title" accessibilityRole="header">
        {t('landlord.title')}
      </Text>
      <Text>{t('landlord.monthLabel', { month: formatMonth(currentMonth) })}</Text>
      {query.isPending ? <Text>{t('landlord.loading')}</Text> : null}
      {query.isError ? (
        <>
          <Text accessibilityRole="alert">{t('landlord.errors.load')}</Text>
          <Button
            label={t('landlord.retry')}
            onPress={() => {
              void query.refetch();
            }}
          />
        </>
      ) : null}
      {query.data?.length === 0 ? <Text>{t('landlord.empty')}</Text> : null}
      {query.data?.map((apartment) => {
        const roleLabel = t(landlordRoleKey(apartment.role));
        const readingsLabel = apartment.readings_complete
          ? t('landlord.readingsComplete')
          : t('landlord.readingsIncomplete');
        const paymentLabel = apartment.payment_confirmed
          ? t('landlord.paymentClosed')
          : t('landlord.paymentOpen');
        const openLabel = t('landlord.openApartment', {
          role: roleLabel,
          id: apartment.apartment_id,
        });
        return (
          <Pressable
            key={apartment.apartment_id}
            accessibilityRole="button"
            accessibilityLabel={openLabel}
            onPress={() => {
              router.push({
                pathname: '/apartments/[apartmentId]',
                params: { apartmentId: apartment.apartment_id },
              });
            }}
            style={styles.cardPress}
          >
            <Card>
              <Text>{roleLabel}</Text>
              <Text>{t('landlord.apartmentId', { id: apartment.apartment_id })}</Text>
              <Text>{readingsLabel}</Text>
              <Text>{paymentLabel}</Text>
            </Card>
          </Pressable>
        );
      })}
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
