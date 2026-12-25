import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useLocalSearchParams } from 'expo-router';
import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Image, Pressable, StyleSheet } from 'react-native';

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
import {
  readingPhotoRefusal,
  readingPhotoRefusalFromUnknown,
  type ReadingPhotoRefusal,
} from '@/features/meters/reading-photo';
import { readingValueOf, type ReadingFormValues } from '@/features/meters/schemas';
import { getFilePicker } from '@/services/file-picker';
import { downloadObject, ObjectTransferError } from '@/services/object-upload';
import { blobToDataUri, FilePickError, type PickedFile } from '@/services/picked-file';
import { minTouchTarget, photoPreviewSize, radius } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

function currentMonthReading(readings: Reading[], month: string): Reading | undefined {
  return readings.find((reading) => reading.month === month);
}

function refusalMessageKey(
  refusal: ReadingPhotoRefusal,
): 'meters.errors.photoPdf' | 'meters.errors.fileTooLarge' | 'meters.errors.photoType' {
  if (refusal === 'pdf') {
    return 'meters.errors.photoPdf';
  }
  if (refusal === 'too_large') {
    return 'meters.errors.fileTooLarge';
  }
  return 'meters.errors.photoType';
}

function pickErrorMessageKey(
  error: unknown,
): 'meters.errors.fileTooLarge' | 'meters.errors.fileType' | 'meters.errors.pickPhoto' {
  if (error instanceof FilePickError) {
    if (error.code === 'too_large') {
      return 'meters.errors.fileTooLarge';
    }
    if (error.code === 'unsupported_type') {
      return 'meters.errors.fileType';
    }
  }
  return 'meters.errors.pickPhoto';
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
  const [pickedPhoto, setPickedPhoto] = useState<PickedFile | null>(null);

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
      if (pickedPhoto) {
        const refusal = readingPhotoRefusal(pickedPhoto);
        if (refusal) {
          throw new MetersRequestError(400, refusal === 'pdf' ? 'photo_pdf' : refusal);
        }
      }
      return submitMonthReading(
        apartmentId,
        meterId,
        monthOf(readOn),
        readingValueOf(values.value),
        readOn,
        pickedPhoto ?? undefined,
      );
    },
    onSuccess: async (reading) => {
      if (!apartmentId || !meterId) {
        return;
      }
      setPickedPhoto(null);
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: queryKeys.readings(apartmentId, meterId) }),
        queryClient.invalidateQueries({
          queryKey: queryKeys.reading(apartmentId, meterId, reading.month),
        }),
        queryClient.invalidateQueries({ queryKey: queryKeys.tasks(apartmentId, reading.month) }),
        queryClient.invalidateQueries({ queryKey: queryKeys.landlordBoard(reading.month) }),
        reading.photo_object_id
          ? queryClient.invalidateQueries({ queryKey: queryKeys.object(reading.photo_object_id) })
          : Promise.resolve(),
      ]);
    },
  });

  const meter = metersQuery.data?.find((item) => item.id === meterId);
  const title = meter ? meterTitle(meter, t(meterKindKey(meter.kind))) : t('meters.readingTitle');
  const readings = readingsQuery.data ?? [];
  const monthReading = monthQuery.data ?? currentMonthReading(readings, currentMonth) ?? null;
  const photoObjectId = monthReading?.photo_object_id ?? null;
  const photoQuery = useQuery({
    queryKey: queryKeys.object(photoObjectId ?? ''),
    queryFn: async () => {
      if (!photoObjectId) {
        throw new ObjectTransferError('missing_object');
      }
      return blobToDataUri(await downloadObject(photoObjectId));
    },
    enabled: photoObjectId !== null,
  });
  const photoUri = photoQuery.data ?? null;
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
              {photoUri ? (
                <Image
                  accessibilityLabel={t('meters.photoAlt')}
                  source={{ uri: photoUri }}
                  style={styles.photo}
                />
              ) : null}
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
            <>
              <Text>{t('meters.photoHint')}</Text>
              <Button
                label={t('meters.attachPhoto')}
                variant="secondary"
                disabled={submit.isPending}
                onPress={() => {
                  void (async () => {
                    setActionError(null);
                    try {
                      // Document picker lists JPEG/PNG/PDF so US-10 can attach a PDF and refuse it on submit.
                      const picked = await getFilePicker().pickDocument();
                      if (picked) {
                        setPickedPhoto(picked);
                      }
                    } catch (error) {
                      setActionError(t(pickErrorMessageKey(error)));
                    }
                  })();
                }}
              />
              {pickedPhoto ? (
                <>
                  <Text>
                    {pickedPhoto.contentType === 'application/pdf'
                      ? t('meters.fileSelected')
                      : t('meters.photoSelected')}
                  </Text>
                  <Button
                    label={t('meters.clearPhoto')}
                    variant="secondary"
                    disabled={submit.isPending}
                    onPress={() => {
                      setPickedPhoto(null);
                    }}
                  />
                </>
              ) : null}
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
                    } else if (error instanceof MetersRequestError && error.code === 'photo_pdf') {
                      setActionError(t('meters.errors.photoPdf'));
                    } else if (error instanceof MetersRequestError && error.code === 'too_large') {
                      setActionError(t('meters.errors.fileTooLarge'));
                    } else if (
                      error instanceof MetersRequestError &&
                      error.code === 'unsupported_type'
                    ) {
                      setActionError(t('meters.errors.photoType'));
                    } else {
                      const rejected = readingPhotoRefusalFromUnknown(error);
                      if (rejected) {
                        setActionError(t(refusalMessageKey(rejected)));
                      } else if (pickedPhoto) {
                        setActionError(t('meters.errors.savePhoto'));
                      } else {
                        setActionError(t('meters.errors.saveReading'));
                      }
                    }
                    throw error;
                  }
                }}
              />
            </>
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
  photo: {
    width: photoPreviewSize,
    height: photoPreviewSize,
    borderRadius: radius.md,
    alignSelf: 'flex-start',
  },
});
