import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useLocalSearchParams } from 'expo-router';
import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Image, Pressable, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import type { Payment } from '@/api/generated/models';
import {
  ApartmentsRequestError,
  fetchApartment,
  parseApartmentId,
} from '@/features/apartments/api';
import { formatMonth, localIsoDate, monthOf } from '@/features/meters/calendar';
import {
  PaymentsRequestError,
  attachMonthReceipt,
  confirmMonthPayment,
  fetchPayment,
  submitMonthPayment,
} from '@/features/payments/api';
import { receiptRefusalFromUnknown, type ReceiptRefusal } from '@/features/payments/receipt';
import {
  apartmentHasTwoSides,
  canAttemptTenantSubmit,
  canConfirmPayment,
  canSubmitPayment,
} from '@/features/payments/roles';
import { getFilePicker } from '@/services/file-picker';
import { downloadObject, ObjectTransferError } from '@/services/object-upload';
import { blobToDataUri, FilePickError, type PickedFile } from '@/services/picked-file';
import { minTouchTarget, photoPreviewSize, radius } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

function statusKey(
  status: Payment['status'],
): 'payments.statusOpen' | 'payments.statusReceipt' | 'payments.statusConfirmed' {
  if (status === 'confirmed') {
    return 'payments.statusConfirmed';
  }
  if (status === 'receipt_attached') {
    return 'payments.statusReceipt';
  }
  return 'payments.statusOpen';
}

function refusalMessageKey(
  refusal: ReceiptRefusal,
): 'payments.errors.fileTooLarge' | 'payments.errors.fileType' {
  return refusal === 'too_large' ? 'payments.errors.fileTooLarge' : 'payments.errors.fileType';
}

function pickErrorMessageKey(
  error: unknown,
): 'payments.errors.fileTooLarge' | 'payments.errors.fileType' | 'payments.errors.pickReceipt' {
  if (error instanceof FilePickError) {
    if (error.code === 'too_large') {
      return 'payments.errors.fileTooLarge';
    }
    if (error.code === 'unsupported_type') {
      return 'payments.errors.fileType';
    }
  }
  return 'payments.errors.pickReceipt';
}

export function PaymentScreen() {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const params = useLocalSearchParams<{ apartmentId?: string | string[] }>();
  const apartmentId = parseApartmentId(params.apartmentId);
  const today = useMemo(() => localIsoDate(), []);
  const currentMonth = monthOf(today);
  const [actionError, setActionError] = useState<string | null>(null);
  const [pickedReceipt, setPickedReceipt] = useState<PickedFile | null>(null);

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

  const paymentQuery = useQuery({
    queryKey: queryKeys.payment(apartmentId ?? '', currentMonth),
    queryFn: () => {
      if (!apartmentId) {
        throw new PaymentsRequestError(404);
      }
      return fetchPayment(apartmentId, currentMonth);
    },
    enabled: apartmentId !== null,
  });

  const refreshPayment = async (month = currentMonth) => {
    if (!apartmentId) {
      return;
    }
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: queryKeys.payment(apartmentId, month) }),
      queryClient.invalidateQueries({ queryKey: queryKeys.tasks(apartmentId, month) }),
      queryClient.invalidateQueries({ queryKey: queryKeys.landlordBoard(month) }),
    ]);
  };

  const attach = useMutation({
    mutationFn: (file: PickedFile) => {
      if (!apartmentId) {
        throw new PaymentsRequestError(404);
      }
      return attachMonthReceipt(apartmentId, currentMonth, file);
    },
    onSuccess: async (payment) => {
      setPickedReceipt(null);
      await refreshPayment(payment.month);
      if (payment.receipt_object_id) {
        await queryClient.invalidateQueries({
          queryKey: queryKeys.object(payment.receipt_object_id),
        });
      }
    },
  });

  const submit = useMutation({
    mutationFn: () => {
      if (!apartmentId) {
        throw new PaymentsRequestError(404);
      }
      return submitMonthPayment(apartmentId, currentMonth);
    },
    onSuccess: async (payment) => {
      await refreshPayment(payment.month);
    },
  });

  const confirm = useMutation({
    mutationFn: () => {
      if (!apartmentId) {
        throw new PaymentsRequestError(404);
      }
      return confirmMonthPayment(apartmentId, currentMonth);
    },
    onSuccess: async (payment) => {
      await refreshPayment(payment.month);
    },
  });

  const payment = paymentQuery.data;
  const receiptObjectId = payment?.receipt_object_id ?? null;
  const receiptQuery = useQuery({
    queryKey: queryKeys.object(receiptObjectId ?? ''),
    queryFn: async () => {
      if (!receiptObjectId) {
        throw new ObjectTransferError('missing_object');
      }
      const blob = await downloadObject(receiptObjectId);
      return { uri: await blobToDataUri(blob), type: blob.type };
    },
    enabled: receiptObjectId !== null,
  });

  const members = apartmentQuery.data?.members;
  const role = apartmentQuery.data?.role;
  const twoSides = apartmentHasTwoSides(members);
  const monthOpen = payment !== undefined && payment.status !== 'confirmed';
  const showSubmit = monthOpen && canSubmitPayment(members);
  const showTenantSubmit = monthOpen && role !== undefined && canAttemptTenantSubmit(role, members);
  const showConfirm = monthOpen && role !== undefined && canConfirmPayment(role, members);
  const busy = attach.isPending || submit.isPending || confirm.isPending;
  const notFound =
    apartmentId === null ||
    (apartmentQuery.error instanceof ApartmentsRequestError &&
      (apartmentQuery.error.status === 404 || apartmentQuery.error.status === 403)) ||
    (paymentQuery.error instanceof PaymentsRequestError &&
      (paymentQuery.error.status === 404 || paymentQuery.error.status === 403));
  const loading =
    (apartmentId !== null && apartmentQuery.isPending) ||
    (apartmentId !== null && paymentQuery.isPending);
  const loadFailed = (apartmentQuery.isError || paymentQuery.isError) && !notFound;
  const receipt = receiptQuery.data;
  const receiptIsImage = Boolean(receipt?.type.startsWith('image/'));

  return (
    <Screen>
      {apartmentId ? (
        <Link href={`/apartments/${apartmentId}/calendar`} asChild>
          <Pressable
            accessibilityRole="link"
            accessibilityLabel={t('payments.backToCalendar')}
            style={styles.link}
          >
            <Text variant="link">{t('payments.backToCalendar')}</Text>
          </Pressable>
        </Link>
      ) : null}
      {loading ? <Text>{t('payments.loading')}</Text> : null}
      {notFound ? <Text accessibilityRole="alert">{t('payments.errors.notFound')}</Text> : null}
      {loadFailed ? (
        <>
          <Text accessibilityRole="alert">{t('payments.errors.load')}</Text>
          <Button
            label={t('payments.retry')}
            onPress={() => {
              void apartmentQuery.refetch();
              void paymentQuery.refetch();
            }}
          />
        </>
      ) : null}
      {apartmentQuery.data && payment ? (
        <>
          <Text variant="title" accessibilityRole="header">
            {t('payments.title')}
          </Text>
          <Text>{t('payments.monthLabel', { month: formatMonth(currentMonth) })}</Text>
          <Text>{t('payments.markHint')}</Text>
          <Card>
            <Text>{t(statusKey(payment.status))}</Text>
            {receipt && receiptIsImage ? (
              <Image
                accessibilityLabel={t('payments.receiptAlt')}
                source={{ uri: receipt.uri }}
                style={styles.receipt}
              />
            ) : null}
            {receipt && !receiptIsImage ? <Text>{t('payments.receiptPdf')}</Text> : null}
            {receiptObjectId && receiptQuery.isError ? (
              <Text accessibilityRole="alert">{t('payments.errors.loadReceipt')}</Text>
            ) : null}
          </Card>
          {twoSides && monthOpen ? <Text>{t('payments.twoSidesHint')}</Text> : null}
          <Text>{t('payments.receiptHint')}</Text>
          <Button
            label={t('payments.attachReceipt')}
            variant="secondary"
            disabled={busy}
            onPress={() => {
              void (async () => {
                setActionError(null);
                try {
                  const picked = await getFilePicker().pickDocument();
                  if (picked) {
                    setPickedReceipt(picked);
                  }
                } catch (error) {
                  setActionError(t(pickErrorMessageKey(error)));
                }
              })();
            }}
          />
          {pickedReceipt ? (
            <>
              <Text>{t('payments.receiptSelected')}</Text>
              <Button
                label={t('payments.saveReceipt')}
                disabled={busy}
                onPress={() => {
                  void (async () => {
                    setActionError(null);
                    try {
                      await attach.mutateAsync(pickedReceipt);
                    } catch (error) {
                      if (error instanceof PaymentsRequestError && error.code === 'too_large') {
                        setActionError(t('payments.errors.fileTooLarge'));
                      } else if (
                        error instanceof PaymentsRequestError &&
                        error.code === 'unsupported_type'
                      ) {
                        setActionError(t('payments.errors.fileType'));
                      } else {
                        const rejected = receiptRefusalFromUnknown(error);
                        if (rejected) {
                          setActionError(t(refusalMessageKey(rejected)));
                        } else {
                          setActionError(t('payments.errors.saveReceipt'));
                        }
                      }
                    }
                  })();
                }}
              />
              <Button
                label={t('payments.clearReceipt')}
                variant="secondary"
                disabled={busy}
                onPress={() => {
                  setPickedReceipt(null);
                }}
              />
            </>
          ) : null}
          {showSubmit || showTenantSubmit ? (
            <Button
              label={t('payments.submit')}
              disabled={busy}
              onPress={() => {
                void (async () => {
                  setActionError(null);
                  try {
                    await submit.mutateAsync();
                  } catch (error) {
                    if (error instanceof PaymentsRequestError && error.status === 409) {
                      setActionError(t('payments.errors.twoSides'));
                    } else {
                      setActionError(t('payments.errors.submit'));
                    }
                  }
                })();
              }}
            />
          ) : null}
          {showConfirm ? (
            <Button
              label={t('payments.confirm')}
              disabled={busy}
              onPress={() => {
                void (async () => {
                  setActionError(null);
                  try {
                    await confirm.mutateAsync();
                  } catch (error) {
                    if (error instanceof PaymentsRequestError && error.code === 'cannot_confirm') {
                      setActionError(t('payments.errors.cannotConfirm'));
                    } else {
                      setActionError(t('payments.errors.confirm'));
                    }
                  }
                })();
              }}
            />
          ) : null}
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
  receipt: {
    width: photoPreviewSize,
    height: photoPreviewSize,
    borderRadius: radius.md,
    alignSelf: 'flex-start',
  },
});
