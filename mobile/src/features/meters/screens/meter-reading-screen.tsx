import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useLocalSearchParams } from 'expo-router';
import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Pressable, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import type { Reading } from '@/api/generated/models';
import {
  ApartmentsRequestError,
  fetchApartment,
  parseApartmentId,
} from '@/features/apartments/api';
import { canSubmitReadings } from '@/features/meters/can-submit';
import {
  formatMonth,
  formatReadOn,
  formatReadingValue,
  localIsoDate,
  monthOf,
} from '@/features/meters/calendar';
import { ReadingForm } from '@/features/meters/components/reading-form';
import {
  MetersRequestError,
  fetchMeters,
  fetchMonthReading,
  fetchReadings,
  parseMeterId,
  submitMonthReading,
} from '@/features/meters/api';
import { meterKindKey, meterTitle } from '@/features/meters/meter-label';
import { readingValueOf, type ReadingFormValues } from '@/features/meters/schemas';
import { minTouchTarget } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

function currentMonthReading(readings: Reading[], month: string): Reading | undefined {
  return readings.find((reading) => reading.month === month);
}

export function MeterReadingScreen() {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const params = useLocalSearchParams<{
    apartmentId?: string | string[];
    meterId?: string | string[];
  }>();
  const apartmentId = parseApartmentId(params.apartmentId);
  const meterId = parseMeterId(params.meterId);
  const today = useMemo(() => localIsoDate(), []);
  const currentMonth = monthOf(today);
  const [actionError, setActionError] = useState<string | null>(null);

  const apartmentQuery = useQuery({
    queryKey: queryKeys.apartment(apartmentId ?? ''),
    queryFn: () => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return fetchApartment(apartmentId);
    },
    enabled: apartmentId !== null,
  });

  const metersQuery = useQuery({
    queryKey: queryKeys.meters(apartmentId ?? ''),
    queryFn: () => {
      if (!apartmentId) {
        throw new MetersRequestError(404);
      }
      return fetchMeters(apartmentId);
    },
    enabled: apartmentId !== null,
  });

  const readingsQuery = useQuery({
    queryKey: queryKeys.readings(apartmentId ?? '', meterId ?? ''),
    queryFn: () => {
      if (!apartmentId || !meterId) {
        throw new MetersRequestError(404);
      }
      return fetchReadings(apartmentId, meterId);
    },
    enabled: apartmentId !== null && meterId !== null,
  });

  const monthQuery = useQuery({
    queryKey: queryKeys.reading(apartmentId ?? '', meterId ?? '', currentMonth),
    queryFn: () => {
      if (!apartmentId || !meterId) {
        throw new MetersRequestError(404);
      }
      return fetchMonthReading(apartmentId, meterId, currentMonth);
    },
    enabled: apartmentId !== null && meterId !== null,
  });

  const submit = useMutation({
    mutationFn: (values: ReadingFormValues) => {
      if (!apartmentId || !meterId) {
        throw new MetersRequestError(404);
      }
      const readOn = values.readOn;
      return submitMonthReading(
        apartmentId,
        meterId,
        monthOf(readOn),
        readingValueOf(values.value),
        readOn,
      );
    },
    onSuccess: async (reading) => {
      if (!apartmentId || !meterId) {
        return;
      }
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: queryKeys.readings(apartmentId, meterId) }),
        queryClient.invalidateQueries({
          queryKey: queryKeys.reading(apartmentId, meterId, reading.month),
        }),
      ]);
    },
  });

  const meter = metersQuery.data?.find((item) => item.id === meterId);
  const title = meter ? meterTitle(meter, t(meterKindKey(meter.kind))) : t('meters.readingTitle');
  const readings = readingsQuery.data ?? [];
  const monthReading = monthQuery.data ?? currentMonthReading(readings, currentMonth) ?? null;
  const maySubmit =
    apartmentQuery.data !== undefined &&
    canSubmitReadings(apartmentQuery.data.role, apartmentQuery.data.members);
  const notFound =
    apartmentId === null ||
    meterId === null ||
    (apartmentQuery.error instanceof ApartmentsRequestError &&
      (apartmentQuery.error.status === 404 || apartmentQuery.error.status === 403)) ||
    (metersQuery.error instanceof MetersRequestError &&
      (metersQuery.error.status === 404 || metersQuery.error.status === 403)) ||
    (readingsQuery.error instanceof MetersRequestError &&
      (readingsQuery.error.status === 404 || readingsQuery.error.status === 403)) ||
    (metersQuery.data !== undefined && meter === undefined);
  const loading =
    (apartmentId !== null && apartmentQuery.isPending) ||
    (apartmentId !== null && metersQuery.isPending) ||
    (meterId !== null && readingsQuery.isPending);

  return (
    <Screen>
      {apartmentId ? (
        <Link href={`/apartments/${apartmentId}`} asChild>
          <Pressable
            accessibilityRole="link"
            accessibilityLabel={t('meters.backToPassport')}
            style={styles.link}
          >
            <Text variant="link">{t('meters.backToPassport')}</Text>
          </Pressable>
        </Link>
      ) : null}
      {loading ? <Text>{t('meters.loading')}</Text> : null}
      {notFound ? <Text accessibilityRole="alert">{t('meters.errors.notFound')}</Text> : null}
      {(apartmentQuery.isError || metersQuery.isError || readingsQuery.isError) && !notFound ? (
        <>
          <Text accessibilityRole="alert">{t('meters.errors.loadReading')}</Text>
          <Button
            label={t('meters.retry')}
            onPress={() => {
              void apartmentQuery.refetch();
              void metersQuery.refetch();
              void readingsQuery.refetch();
              void monthQuery.refetch();
            }}
          />
        </>
      ) : null}
      {meter && apartmentQuery.data && readingsQuery.data ? (
        <>
          <Text variant="title" accessibilityRole="header">
            {title}
          </Text>
          <Text>{t('meters.monthLabel', { month: formatMonth(currentMonth) })}</Text>
          {monthReading ? (
            <Card>
              <Text>
                {t('meters.currentReading', {
                  value: formatReadingValue(monthReading.value),
                  date: formatReadOn(monthReading.read_on),
                })}
              </Text>
            </Card>
          ) : (
            <Text>{t('meters.emptyMonth')}</Text>
          )}
          {readings
            .filter((reading) => reading.month !== currentMonth)
            .map((reading) => (
              <Card key={`${reading.meter_id}-${reading.month}`}>
                <Text>
                  {t('meters.pastReading', {
                    month: formatMonth(reading.month),
                    value: formatReadingValue(reading.value),
                    date: formatReadOn(reading.read_on),
                  })}
                </Text>
              </Card>
            ))}
          {maySubmit ? (
            <ReadingForm
              defaultReadOn={today}
              pending={submit.isPending}
              onSubmit={async (values) => {
                setActionError(null);
                try {
                  await submit.mutateAsync(values);
                } catch (error) {
                  if (error instanceof MetersRequestError && error.code === 'cannot_submit') {
                    setActionError(t('meters.errors.cannotSubmit'));
                  } else {
                    setActionError(t('meters.errors.saveReading'));
                  }
                  throw error;
                }
              }}
            />
          ) : (
            <Text>{t('meters.viewOnly')}</Text>
          )}
          {actionError ? <Text accessibilityRole="alert">{actionError}</Text> : null}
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
