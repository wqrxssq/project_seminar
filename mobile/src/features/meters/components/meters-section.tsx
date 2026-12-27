import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Pressable, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import type { CreateMeterRequestKind, Meter } from '@/api/generated/models';
import { AddMeterForm } from '@/features/meters/components/add-meter-form';
import { MetersRequestError, addMeter, fetchMeters } from '@/features/meters/api';
import { localIsoDate, monthOf } from '@/features/meters/calendar';
import { meterKindKey, meterTitle } from '@/features/meters/meter-label';
import { minTouchTarget } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Text } from '@/shared/ui/text';

type MetersSectionProps = {
  apartmentId: string;
};

export function MetersSection({ apartmentId }: MetersSectionProps) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [actionError, setActionError] = useState<string | null>(null);

  const query = useQuery({
    queryKey: queryKeys.meters(apartmentId),
    queryFn: () => fetchMeters(apartmentId),
  });

  const create = useMutation({
    mutationFn: ({ kind, name }: { kind: CreateMeterRequestKind; name?: string }) =>
      addMeter(apartmentId, kind, name),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: queryKeys.meters(apartmentId) }),
        queryClient.invalidateQueries({
          queryKey: queryKeys.tasks(apartmentId, monthOf(localIsoDate())),
        }),
        queryClient.invalidateQueries({
          queryKey: queryKeys.landlordBoard(monthOf(localIsoDate())),
        }),
      ]);
    },
  });

  const runAdd = async (kind: CreateMeterRequestKind, name?: string) => {
    setActionError(null);
    try {
      await create.mutateAsync({ kind, name });
    } catch {
      setActionError(t('meters.errors.saveMeter'));
    }
  };

  const meters = query.data ?? [];

  return (
    <>
      <Text variant="title" accessibilityRole="header">
        {t('meters.title')}
      </Text>
      {query.isPending ? <Text>{t('meters.loading')}</Text> : null}
      {query.isError ? (
        <>
          <Text accessibilityRole="alert">
            {query.error instanceof MetersRequestError &&
            (query.error.status === 403 || query.error.status === 404)
              ? t('meters.errors.notFound')
              : t('meters.errors.load')}
          </Text>
          <Button
            label={t('meters.retry')}
            onPress={() => {
              void query.refetch();
            }}
          />
        </>
      ) : null}
      {query.data && meters.length === 0 ? <Text>{t('meters.empty')}</Text> : null}
      {meters.map((meter: Meter) => {
        const title = meterTitle(meter, t(meterKindKey(meter.kind)));
        return (
          <Card key={meter.id}>
            <Text>{title}</Text>
            <Link href={`/apartments/${apartmentId}/meters/${meter.id}`} asChild>
              <Pressable
                accessibilityRole="link"
                accessibilityLabel={t('meters.openMeter', { name: title })}
                style={styles.link}
              >
                <Text variant="link">{t('meters.openMeter', { name: title })}</Text>
              </Pressable>
            </Link>
          </Card>
        );
      })}
      {query.data ? (
        <AddMeterForm
          pending={create.isPending}
          onAddReady={(kind) => runAdd(kind)}
          onAddCustom={(name) => runAdd('custom', name)}
        />
      ) : null}
      {actionError ? <Text accessibilityRole="alert">{actionError}</Text> : null}
    </>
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
